//go:generate mockgen -source=prediction_service.go -destination=prediction_service_mock.go -package=services
package services

import (
	"time"

	svcerr "github.com/lauralesteves/copa-guru-backend/internal/middlewares"
	"github.com/lauralesteves/copa-guru-backend/internal/models"
	"github.com/lauralesteves/copa-guru-backend/internal/repositories"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type PredictionService interface {
	BatchUpsert(userID string, predictions []models.PredictionInput) (*models.BatchResult, error)
	ListMyPredictions(userID string, stage string, group string) (*models.UserPredictions, error)
	ListByMatch(matchNumber int) (*models.MatchPredictions, error)
}

type predictionService struct {
	matchRepo      repositories.MatchRepository
	predictionRepo repositories.PredictionRepository
	now            func() time.Time
}

func NewPredictionService(
	matchRepo repositories.MatchRepository,
	predictionRepo repositories.PredictionRepository,
) PredictionService {
	return &predictionService{
		matchRepo:      matchRepo,
		predictionRepo: predictionRepo,
		now:            time.Now,
	}
}

func (s *predictionService) BatchUpsert(userID string, predictions []models.PredictionInput) (*models.BatchResult, error) {
	id, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return nil, svcerr.NewValidationError("invalid user ID")
	}

	if len(predictions) > 104 {
		return nil, svcerr.NewValidationError("at most 104 predictions are allowed")
	}
	numbers := make([]int, 0, len(predictions))
	seen := make(map[int]bool)
	invalid := make(map[int]models.RejectedPrediction)
	for i, input := range predictions {
		var code models.RejectionCode
		var reason string
		switch {
		case input.Goals1 == nil || input.Goals2 == nil:
			code, reason = models.GoalsRequired, "goals are required"
		case *input.Goals1 < 0 || *input.Goals1 > 99 || *input.Goals2 < 0 || *input.Goals2 > 99:
			code, reason = models.InvalidScore, "score needs to be between 0 and 99"
		case seen[input.MatchNumber]:
			code, reason = models.DuplicatedMatch, "duplicate match number"
		default:
			seen[input.MatchNumber] = true
			numbers = append(numbers, input.MatchNumber)
			continue
		}
		invalid[i] = models.RejectedPrediction{Index: i, MatchNumber: input.MatchNumber, Code: code, Reason: reason}
	}
	byNumber := make(map[int]*models.Match, len(numbers))
	if len(numbers) > 0 {
		matches, err := s.matchRepo.FindByMatchNumbers(numbers)
		if err != nil {
			return nil, svcerr.NewInternalError("failed to find matches", err)
		}
		for _, match := range matches {
			byNumber[match.MatchNumber] = match
		}
	}
	accepted := make([]*models.Prediction, 0, len(numbers))
	rejected := make([]models.RejectedPrediction, 0)
	now := s.now()
	for idx, input := range predictions {
		if rejection, ok := invalid[idx]; ok {
			rejected = append(rejected, rejection)
			continue
		}
		match := byNumber[input.MatchNumber]
		if match == nil {
			rejected = append(rejected, models.RejectedPrediction{
				Index:       idx,
				MatchNumber: input.MatchNumber,
				Code:        models.MatchNotFound, Reason: "match not found",
			})
			continue
		}

		if !canPredict(match, now) {
			rejected = append(rejected, models.RejectedPrediction{
				Index:       idx,
				MatchNumber: input.MatchNumber,
				Code:        models.PredictionClosed, Reason: "predictions are closed for this match",
			})
			continue
		}

		accepted = append(accepted, &models.Prediction{
			UserID:      id,
			MatchID:     match.ID,
			MatchNumber: match.MatchNumber,
			Goals1:      *input.Goals1,
			Goals2:      *input.Goals2,
		})
	}

	if len(accepted) == 0 {
		return &models.BatchResult{
			Saved:    0,
			Rejected: rejected,
		}, nil
	}

	saved, err := s.predictionRepo.BulkUpsert(accepted)
	if err != nil {
		return nil, svcerr.NewInternalError("failed to save prediction", err)
	}

	return &models.BatchResult{
		Saved:    saved,
		Rejected: rejected,
	}, nil

}

// canPredict reports whether a scheduled match has yet to start.
func canPredict(match *models.Match, now time.Time) bool {
	return match.Status == models.MatchStatusScheduled && match.Date.After(now)
}

// ListMyPredictions returns the user's predictions and totals for finished matches.
func (s *predictionService) ListMyPredictions(userID, stage, group string) (*models.UserPredictions, error) {
	id, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return nil, svcerr.NewValidationError("invalid user ID")
	}

	filters := models.PredictionFilters{
		Stage: stage,
		Group: group,
	}

	records, err := s.predictionRepo.ListByUserWithMatch(id, filters)
	if err != nil {
		return nil, svcerr.NewInternalError("failed to list predictions", err)
	}

	summary := models.PredictionSummary{Total: len(records)}
	for _, record := range records {
		if record.Match == nil || record.Match.Status != models.MatchStatusFinished || record.Points == nil {
			continue
		}
		summary.TotalPoints += *record.Points
		switch *record.Points {
		case models.PointsExactScore:
			summary.ExactScores++
		case models.PointsCorrectResult:
			summary.CorrectResults++
		}
	}
	return &models.UserPredictions{Predictions: records, Summary: summary}, nil
}

// ListByMatch returns public predictions for a finished match.
func (s *predictionService) ListByMatch(matchNumber int) (*models.MatchPredictions, error) {
	match, err := s.matchRepo.FindByMatchNumber(matchNumber)
	if err != nil {
		return nil, svcerr.NewInternalError("failed to find match by number", err)
	}
	if match == nil {
		return nil, svcerr.NewNotFoundError("match not found")
	}

	if match.Status != models.MatchStatusFinished {
		return nil, svcerr.NewForbiddenError("predictions are only available after the match has finished")
	}

	records, err := s.predictionRepo.ListByMatchWithUser(match.ID)
	if err != nil {
		return nil, svcerr.NewInternalError("failed to list users prediction in this match", err)
	}

	return &models.MatchPredictions{Match: match, Predictions: records}, nil
}
