//go:generate mockgen -source=match_result_service.go -destination=match_result_service_mock.go -package=services

package services

import (
	"errors"
	"log/slog"
	"strings"

	svcerr "github.com/lauralesteves/copa-guru-backend/internal/middlewares"
	"github.com/lauralesteves/copa-guru-backend/internal/models"
	"github.com/lauralesteves/copa-guru-backend/internal/repositories"
)

// MatchResultService handles manual result updates made by an admin, the
// fallback for when the football-data.org sync fails.
type MatchResultService interface {
	UpdateResult(matchNumber int, update models.MatchResultUpdate) (*models.MatchResultOutcome, error)
}

type matchResultService struct {
	matchRepo          repositories.MatchRepository
	scoringService     ScoringService
	leaderboardService LeaderboardService
}

func NewMatchResultService(matchRepo repositories.MatchRepository, scoringService ScoringService, leaderboardService LeaderboardService) MatchResultService {
	return &matchResultService{
		matchRepo:          matchRepo,
		scoringService:     scoringService,
		leaderboardService: leaderboardService,
	}
}

// UpdateResult sets the score and status of a match. LIVE and FINISHED
// require both goals; SCHEDULED, POSTPONED and CANCELLED take none and clear
// any stored score. When update.Recalculate is set, which only FINISHED
// allows, the predictions of the match are scored and the leaderboard is
// rebuilt. The update is idempotent, so a failed recalculation can be retried
// by repeating the request.
func (s *matchResultService) UpdateResult(matchNumber int, update models.MatchResultUpdate) (*models.MatchResultOutcome, error) {
	update.Status = models.MatchStatus(strings.ToUpper(strings.TrimSpace(string(update.Status))))
	if err := validateResultUpdate(matchNumber, update); err != nil {
		return nil, err
	}

	if update.Status.RequiresScore() {
		err := s.matchRepo.UpdateResult(matchNumber, *update.Goals1, *update.Goals2, update.Status)
		if err := s.writeError(matchNumber, err); err != nil {
			return nil, err
		}
	} else {
		err := s.matchRepo.UpdateStatus(matchNumber, update.Status)
		if err := s.writeError(matchNumber, err); err != nil {
			return nil, err
		}
	}

	match, err := s.matchRepo.FindByMatchNumber(matchNumber)
	if err != nil {
		slog.Error("failed to reload match", "matchNumber", matchNumber, "error", err)
		return nil, svcerr.NewInternalError("failed to reload match", err)
	}
	if match == nil {
		return nil, svcerr.NewNotFoundError("match not found")
	}

	slog.Info("match result updated manually", "matchNumber", matchNumber, "status", match.Status)
	outcome := &models.MatchResultOutcome{Match: match}

	if !update.Recalculate {
		return outcome, nil
	}

	score, err := s.scoringService.ScoreMatch(match.ID.Hex())
	if err != nil {
		slog.Error("failed to recalculate scores", "matchNumber", matchNumber, "error", err)
		return nil, err
	}
	if err := s.leaderboardService.RebuildLeaderboard(); err != nil {
		slog.Error("failed to rebuild leaderboard", "matchNumber", matchNumber, "error", err)
		return nil, err
	}

	outcome.Score = score
	return outcome, nil
}

func (s *matchResultService) writeError(matchNumber int, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, repositories.ErrMatchNotFound) {
		return svcerr.NewNotFoundError("match not found")
	}
	slog.Error("failed to update match result", "matchNumber", matchNumber, "error", err)
	return svcerr.NewInternalError("failed to update match result", err)
}

func validateResultUpdate(matchNumber int, update models.MatchResultUpdate) error {
	if matchNumber <= 0 {
		return svcerr.NewValidationError("invalid match number")
	}
	if !update.Status.IsValid() {
		return svcerr.NewValidationError("invalid status")
	}

	hasGoals := update.Goals1 != nil || update.Goals2 != nil
	if update.Status.RequiresScore() {
		if update.Goals1 == nil || update.Goals2 == nil {
			return svcerr.NewValidationError("goals1 and goals2 are required for status " + string(update.Status))
		}
		if !validGoals(*update.Goals1) || !validGoals(*update.Goals2) {
			return svcerr.NewValidationError("goals must be between 0 and 99")
		}
	} else if hasGoals {
		return svcerr.NewValidationError("goals are not allowed for status " + string(update.Status))
	}

	if update.Recalculate && update.Status != models.MatchStatusFinished {
		return svcerr.NewValidationError("recalculate requires status FINISHED")
	}
	return nil
}

func validGoals(goals int) bool {
	return goals >= models.MinGoals && goals <= models.MaxGoals
}
