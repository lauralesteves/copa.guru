//go:generate mockgen -source=match_service.go -destination=match_service_mock.go -package=services

package services

import (
	"log/slog"
	"strings"

	svcerr "github.com/lauralesteves/copa-guru-backend/internal/middlewares"
	"github.com/lauralesteves/copa-guru-backend/internal/models"
	"github.com/lauralesteves/copa-guru-backend/internal/repositories"
)

type MatchService interface {
	ListMatches(filters models.MatchFilters) ([]*models.Match, error)
	GetMatch(matchNumber int) (*models.MatchDetail, error)
}

type matchService struct {
	matchRepo      repositories.MatchRepository
	predictionRepo repositories.PredictionRepository
}

func NewMatchService(matchRepo repositories.MatchRepository, predictionRepo repositories.PredictionRepository) MatchService {
	return &matchService{
		matchRepo:      matchRepo,
		predictionRepo: predictionRepo,
	}
}

// ListMatches returns the matches ordered by match number, narrowed by stage,
// group and status. Filters are case insensitive; empty filters are ignored.
func (s *matchService) ListMatches(filters models.MatchFilters) ([]*models.Match, error) {
	filters = models.MatchFilters{
		Stage:  strings.ToUpper(strings.TrimSpace(filters.Stage)),
		Group:  strings.ToUpper(strings.TrimSpace(filters.Group)),
		Status: models.MatchStatus(strings.ToUpper(strings.TrimSpace(string(filters.Status)))),
	}

	if filters.Stage != "" && !models.IsValidStage(filters.Stage) {
		return nil, svcerr.NewValidationError("invalid stage")
	}
	if filters.Group != "" && !models.IsValidGroup(filters.Group) {
		return nil, svcerr.NewValidationError("invalid group")
	}
	if filters.Status != "" && !filters.Status.IsValid() {
		return nil, svcerr.NewValidationError("invalid status")
	}

	matches, err := s.matchRepo.FindAll(filters)
	if err != nil {
		slog.Error("failed to list matches", "error", err)
		return nil, svcerr.NewInternalError("failed to list matches", err)
	}
	return matches, nil
}

// GetMatch returns a match with its prediction count. Once the match is
// FINISHED, the home win, draw and away win distribution is included too.
func (s *matchService) GetMatch(matchNumber int) (*models.MatchDetail, error) {
	if matchNumber <= 0 {
		return nil, svcerr.NewValidationError("invalid match number")
	}

	match, err := s.matchRepo.FindByMatchNumber(matchNumber)
	if err != nil {
		slog.Error("failed to get match", "matchNumber", matchNumber, "error", err)
		return nil, svcerr.NewInternalError("failed to get match", err)
	}
	if match == nil {
		return nil, svcerr.NewNotFoundError("match not found")
	}

	count, err := s.predictionRepo.CountByMatchId(match.ID)
	if err != nil {
		slog.Error("failed to count predictions", "matchNumber", matchNumber, "error", err)
		return nil, svcerr.NewInternalError("failed to count predictions", err)
	}

	detail := &models.MatchDetail{Match: match, PredictionCount: count}

	if match.Status == models.MatchStatusFinished {
		distribution, err := s.predictionRepo.GetDistribution(match.ID)
		if err != nil {
			slog.Error("failed to get prediction distribution", "matchNumber", matchNumber, "error", err)
			return nil, svcerr.NewInternalError("failed to get prediction distribution", err)
		}
		detail.Distribution = distribution
	}

	return detail, nil
}
