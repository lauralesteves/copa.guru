//go:generate mockgen -source=calculate_scores_service.go -destination=calculate_scores_service_mock.go -package=services

package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	svcerr "github.com/lauralesteves/copa-guru-backend/internal/middlewares"
	"github.com/lauralesteves/copa-guru-backend/internal/models"
	"github.com/lauralesteves/copa-guru-backend/internal/repositories"
	"github.com/lauralesteves/copa-guru-backend/internal/services/external/leaderboard_trigger"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// ErrLeaderboardTrigger is returned (wrapped) when the points of a match were
// saved but the leaderboard rebuild could not be started.
var ErrLeaderboardTrigger = errors.New("failed to trigger leaderboard rebuild")

// CalculateScoresService scores the predictions of a finished match and then
// asks for the leaderboard to be rebuilt.
type CalculateScoresService interface {
	// CalculateScores is idempotent: points are overwritten, never added, so
	// running it again for the same match gives the same result. When the
	// rebuild trigger fails, the outcome is returned together with an error
	// wrapping ErrLeaderboardTrigger, so the caller can retry the whole run.
	CalculateScores(ctx context.Context, req models.CalculateScoresRequest) (*models.CalculateScoresOutcome, error)
}

type calculateScoresService struct {
	matchRepo      repositories.MatchRepository
	scoringService ScoringService
	trigger        leaderboard_trigger.LeaderboardTrigger
}

func NewCalculateScoresService(
	matchRepo repositories.MatchRepository,
	scoringService ScoringService,
	trigger leaderboard_trigger.LeaderboardTrigger,
) CalculateScoresService {
	return &calculateScoresService{matchRepo: matchRepo, scoringService: scoringService, trigger: trigger}
}

func (s *calculateScoresService) CalculateScores(ctx context.Context, req models.CalculateScoresRequest) (*models.CalculateScoresOutcome, error) {
	match, err := s.findMatch(req)
	if err != nil {
		return nil, err
	}
	if match.Status != models.MatchStatusFinished {
		return nil, svcerr.NewValidationError(fmt.Sprintf("match %d is not finished (status %s)", match.MatchNumber, match.Status))
	}

	score, err := s.scoringService.ScoreMatch(match.ID.Hex())
	if err != nil {
		slog.Error("failed to score match", "matchId", match.ID.Hex(), "matchNumber", match.MatchNumber, "error", err)
		return nil, err
	}

	outcome := &models.CalculateScoresOutcome{Match: match, Score: score}

	if err := s.trigger.Trigger(ctx, match.ID.Hex()); err != nil {
		slog.Error("failed to trigger leaderboard rebuild", "matchId", match.ID.Hex(), "matchNumber", match.MatchNumber, "error", err)
		return outcome, fmt.Errorf("%w: %w", ErrLeaderboardTrigger, err)
	}

	return outcome, nil
}

// findMatch resolves the match of the request by ID or by number.
func (s *calculateScoresService) findMatch(req models.CalculateScoresRequest) (*models.Match, error) {
	matchID := strings.TrimSpace(req.MatchID)
	hasID := matchID != ""
	hasNumber := req.MatchNumber != 0

	switch {
	case hasID && hasNumber:
		return nil, svcerr.NewValidationError("provide either matchId or matchNumber, not both")
	case !hasID && !hasNumber:
		return nil, svcerr.NewValidationError("matchId or matchNumber is required")
	}

	var (
		match *models.Match
		err   error
	)
	if hasID {
		id, parseErr := bson.ObjectIDFromHex(matchID)
		if parseErr != nil {
			return nil, svcerr.NewValidationError("invalid match ID")
		}
		match, err = s.matchRepo.Get(id)
	} else {
		if req.MatchNumber < 0 {
			return nil, svcerr.NewValidationError("invalid match number")
		}
		match, err = s.matchRepo.FindByMatchNumber(req.MatchNumber)
	}
	if err != nil {
		slog.Error("failed to find match", "matchId", matchID, "matchNumber", req.MatchNumber, "error", err)
		return nil, svcerr.NewInternalError("failed to find match", err)
	}
	if match == nil {
		return nil, svcerr.NewNotFoundError("match not found")
	}
	return match, nil
}
