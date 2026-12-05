package services

import (
	"context"
	"errors"
	"reflect"
	"testing"

	svcerr "github.com/lauralesteves/copa-guru-backend/internal/middlewares"
	"github.com/lauralesteves/copa-guru-backend/internal/models"
	"github.com/lauralesteves/copa-guru-backend/internal/repositories"
	"github.com/lauralesteves/copa-guru-backend/internal/services/external/leaderboard_trigger"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.uber.org/mock/gomock"
)

type calculateScoresMocks struct {
	matchRepo *repositories.MockMatchRepository
	scoring   *MockScoringService
	trigger   *leaderboard_trigger.MockLeaderboardTrigger
}

func setupCalculateScoresService(t *testing.T) (*calculateScoresMocks, CalculateScoresService) {
	t.Helper()
	ctrl := gomock.NewController(t)
	m := &calculateScoresMocks{
		matchRepo: repositories.NewMockMatchRepository(ctrl),
		scoring:   NewMockScoringService(ctrl),
		trigger:   leaderboard_trigger.NewMockLeaderboardTrigger(ctrl),
	}
	return m, NewCalculateScoresService(m.matchRepo, m.scoring, m.trigger)
}

func scoredMatch(id bson.ObjectID, number int) *models.Match {
	return &models.Match{ID: id, MatchNumber: number, Status: models.MatchStatusFinished, Goals1: intPtr(2), Goals2: intPtr(1)}
}

func TestCalculateScores_ByMatchID(t *testing.T) {
	m, svc := setupCalculateScoresService(t)
	matchID := bson.NewObjectID()
	score := &models.ScoreResult{Total: 3, ExactScores: 1, CorrectResults: 1}

	gomock.InOrder(
		m.matchRepo.EXPECT().Get(matchID).Return(scoredMatch(matchID, 7), nil),
		m.scoring.EXPECT().ScoreMatch(matchID.Hex()).Return(score, nil),
		m.trigger.EXPECT().Trigger(gomock.Any(), matchID.Hex()).Return(nil),
	)

	outcome, err := svc.CalculateScores(context.Background(), models.CalculateScoresRequest{MatchID: matchID.Hex()})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if outcome.Match.MatchNumber != 7 || outcome.Score != score {
		t.Errorf("outcome = %+v, want match 7 and score %+v", outcome, score)
	}
}

func TestCalculateScores_ByMatchNumber(t *testing.T) {
	m, svc := setupCalculateScoresService(t)
	matchID := bson.NewObjectID()
	score := &models.ScoreResult{}

	gomock.InOrder(
		m.matchRepo.EXPECT().FindByMatchNumber(42).Return(scoredMatch(matchID, 42), nil),
		m.scoring.EXPECT().ScoreMatch(matchID.Hex()).Return(score, nil),
		m.trigger.EXPECT().Trigger(gomock.Any(), matchID.Hex()).Return(nil),
	)

	outcome, err := svc.CalculateScores(context.Background(), models.CalculateScoresRequest{MatchNumber: 42})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if outcome.Match.ID != matchID {
		t.Errorf("Match.ID = %v, want %v", outcome.Match.ID, matchID)
	}
}

func TestCalculateScores_InvalidRequest(t *testing.T) {
	tests := []struct {
		name string
		req  models.CalculateScoresRequest
	}{
		{"empty payload", models.CalculateScoresRequest{}},
		{"blank match ID", models.CalculateScoresRequest{MatchID: "   "}},
		{"invalid match ID", models.CalculateScoresRequest{MatchID: "not-an-object-id"}},
		{"negative match number", models.CalculateScoresRequest{MatchNumber: -1}},
		{"both identifiers", models.CalculateScoresRequest{MatchID: bson.NewObjectID().Hex(), MatchNumber: 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, svc := setupCalculateScoresService(t) // no calls expected

			outcome, err := svc.CalculateScores(context.Background(), tt.req)
			assertServiceError(t, err, svcerr.ErrValidation)
			if outcome != nil {
				t.Errorf("outcome = %+v, want nil", outcome)
			}
		})
	}
}

func TestCalculateScores_MatchNotFound(t *testing.T) {
	m, svc := setupCalculateScoresService(t)
	m.matchRepo.EXPECT().FindByMatchNumber(999).Return(nil, nil)

	_, err := svc.CalculateScores(context.Background(), models.CalculateScoresRequest{MatchNumber: 999})
	assertServiceError(t, err, svcerr.ErrNotFound)
}

func TestCalculateScores_RepositoryError(t *testing.T) {
	m, svc := setupCalculateScoresService(t)
	matchID := bson.NewObjectID()
	m.matchRepo.EXPECT().Get(matchID).Return(nil, errors.New("connection refused"))

	_, err := svc.CalculateScores(context.Background(), models.CalculateScoresRequest{MatchID: matchID.Hex()})
	assertServiceError(t, err, svcerr.ErrInternal)
}

func TestCalculateScores_MatchNotFinished(t *testing.T) {
	for _, status := range []models.MatchStatus{models.MatchStatusScheduled, models.MatchStatusLive, models.MatchStatusPostponed, models.MatchStatusCancelled} {
		t.Run(string(status), func(t *testing.T) {
			m, svc := setupCalculateScoresService(t)
			matchID := bson.NewObjectID()
			m.matchRepo.EXPECT().Get(matchID).Return(&models.Match{ID: matchID, MatchNumber: 3, Status: status}, nil)
			// ScoreMatch and Trigger must not be called.

			_, err := svc.CalculateScores(context.Background(), models.CalculateScoresRequest{MatchID: matchID.Hex()})
			assertServiceError(t, err, svcerr.ErrValidation)
		})
	}
}

func TestCalculateScores_ScoringError(t *testing.T) {
	m, svc := setupCalculateScoresService(t)
	matchID := bson.NewObjectID()
	m.matchRepo.EXPECT().Get(matchID).Return(scoredMatch(matchID, 1), nil)
	m.scoring.EXPECT().ScoreMatch(matchID.Hex()).Return(nil, svcerr.NewInternalError("failed to update prediction points", errors.New("boom")))
	// Trigger must not be called when scoring fails.

	_, err := svc.CalculateScores(context.Background(), models.CalculateScoresRequest{MatchID: matchID.Hex()})
	assertServiceError(t, err, svcerr.ErrInternal)
}

func TestCalculateScores_TriggerError(t *testing.T) {
	m, svc := setupCalculateScoresService(t)
	matchID := bson.NewObjectID()
	score := &models.ScoreResult{Total: 2}
	m.matchRepo.EXPECT().Get(matchID).Return(scoredMatch(matchID, 1), nil)
	m.scoring.EXPECT().ScoreMatch(matchID.Hex()).Return(score, nil)
	m.trigger.EXPECT().Trigger(gomock.Any(), matchID.Hex()).Return(errors.New("access denied"))

	outcome, err := svc.CalculateScores(context.Background(), models.CalculateScoresRequest{MatchID: matchID.Hex()})
	if !errors.Is(err, ErrLeaderboardTrigger) {
		t.Fatalf("err = %v, want ErrLeaderboardTrigger", err)
	}
	if outcome == nil || outcome.Score != score {
		t.Errorf("outcome = %+v, want the score summary", outcome)
	}
}

// TestCalculateScores_Idempotent runs the worker twice for the same match with
// the real ScoringService: both runs write the same absolute points and report
// the same summary, so a retry never double counts.
func TestCalculateScores_Idempotent(t *testing.T) {
	ctrl := gomock.NewController(t)
	matchRepo := repositories.NewMockMatchRepository(ctrl)
	predRepo := repositories.NewMockPredictionRepository(ctrl)
	trigger := leaderboard_trigger.NewMockLeaderboardTrigger(ctrl)
	svc := NewCalculateScoresService(matchRepo, NewScoringService(matchRepo, predRepo), trigger)

	matchID := bson.NewObjectID()
	match := scoredMatch(matchID, 10) // 2 x 1
	exact, correct, wrong := bson.NewObjectID(), bson.NewObjectID(), bson.NewObjectID()
	previous := intPtr(10) // points from an earlier run
	predictions := []*models.Prediction{
		{ID: exact, MatchID: matchID, Goals1: 2, Goals2: 1, Points: previous},
		{ID: correct, MatchID: matchID, Goals1: 1, Goals2: 0, Points: intPtr(5)},
		{ID: wrong, MatchID: matchID, Goals1: 0, Goals2: 0, Points: intPtr(0)},
	}
	want := []models.PointsUpdate{
		{PredictionID: exact, Points: models.PointsExactScore},
		{PredictionID: correct, Points: models.PointsCorrectResult},
		{PredictionID: wrong, Points: 0},
	}

	var written [][]models.PointsUpdate
	matchRepo.EXPECT().Get(matchID).Return(match, nil).Times(4) // worker + ScoreMatch, per run
	predRepo.EXPECT().ListByMatchId(matchID).Return(predictions, nil).Times(2)
	predRepo.EXPECT().BulkUpdatePoints(gomock.Any()).DoAndReturn(func(u []models.PointsUpdate) error {
		written = append(written, u)
		return nil
	}).Times(2)
	trigger.EXPECT().Trigger(gomock.Any(), matchID.Hex()).Return(nil).Times(2)

	req := models.CalculateScoresRequest{MatchID: matchID.Hex()}
	first, err := svc.CalculateScores(context.Background(), req)
	if err != nil {
		t.Fatalf("first run: %v", err)
	}
	second, err := svc.CalculateScores(context.Background(), req)
	if err != nil {
		t.Fatalf("second run: %v", err)
	}

	if !reflect.DeepEqual(written[0], want) || !reflect.DeepEqual(written[1], want) {
		t.Errorf("points written = %+v, want %+v on both runs", written, want)
	}
	wantScore := models.ScoreResult{Total: 3, ExactScores: 1, CorrectResults: 1}
	if *first.Score != wantScore || *second.Score != wantScore {
		t.Errorf("scores = %+v / %+v, want %+v", *first.Score, *second.Score, wantScore)
	}
}
