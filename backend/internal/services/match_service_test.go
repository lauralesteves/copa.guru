package services

import (
	"errors"
	"testing"

	svcerr "github.com/lauralesteves/copa-guru-backend/internal/middlewares"
	"github.com/lauralesteves/copa-guru-backend/internal/models"
	"github.com/lauralesteves/copa-guru-backend/internal/repositories"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.uber.org/mock/gomock"
)

func setupMatchService(t *testing.T) (*gomock.Controller, *repositories.MockMatchRepository, *repositories.MockPredictionRepository, MatchService) {
	ctrl := gomock.NewController(t)
	mockMatch := repositories.NewMockMatchRepository(ctrl)
	mockPrediction := repositories.NewMockPredictionRepository(ctrl)
	svc := NewMatchService(mockMatch, mockPrediction)
	return ctrl, mockMatch, mockPrediction, svc
}

func assertServiceErrorCode(t *testing.T, err error, code svcerr.ErrorCode) {
	t.Helper()
	var svcErr *svcerr.ServiceError
	if !errors.As(err, &svcErr) {
		t.Fatalf("expected ServiceError, got %v", err)
	}
	if svcErr.Code != code {
		t.Errorf("Code = %d, want %d", svcErr.Code, code)
	}
}

// --- ListMatches ---

func TestListMatches_NoFilters(t *testing.T) {
	ctrl, mockMatch, _, svc := setupMatchService(t)
	defer ctrl.Finish()

	matches := []*models.Match{{MatchNumber: 1}, {MatchNumber: 2}}
	mockMatch.EXPECT().FindAll(models.MatchFilters{}).Return(matches, nil)

	result, err := svc.ListMatches(models.MatchFilters{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 2 {
		t.Errorf("len(result) = %d, want 2", len(result))
	}
}

func TestListMatches_NormalizesFilters(t *testing.T) {
	ctrl, mockMatch, _, svc := setupMatchService(t)
	defer ctrl.Finish()

	mockMatch.EXPECT().FindAll(models.MatchFilters{
		Stage:  models.StageGroup,
		Group:  "C",
		Status: models.MatchStatusFinished,
	}).Return([]*models.Match{}, nil)

	_, err := svc.ListMatches(models.MatchFilters{Stage: "group_stage", Group: " c ", Status: "finished"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestListMatches_InvalidFilters(t *testing.T) {
	tests := []struct {
		name    string
		filters models.MatchFilters
	}{
		{"stage", models.MatchFilters{Stage: "ROUND_OF_8"}},
		{"group", models.MatchFilters{Group: "Z"}},
		{"status", models.MatchFilters{Status: "PLAYING"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl, _, _, svc := setupMatchService(t)
			defer ctrl.Finish()

			_, err := svc.ListMatches(tt.filters)
			assertServiceErrorCode(t, err, svcerr.ErrValidation)
		})
	}
}

func TestListMatches_RepoError(t *testing.T) {
	ctrl, mockMatch, _, svc := setupMatchService(t)
	defer ctrl.Finish()

	mockMatch.EXPECT().FindAll(gomock.Any()).Return(nil, errors.New("db error"))

	_, err := svc.ListMatches(models.MatchFilters{})
	assertServiceErrorCode(t, err, svcerr.ErrInternal)
}

// --- GetMatch ---

func TestGetMatch_Scheduled(t *testing.T) {
	ctrl, mockMatch, mockPrediction, svc := setupMatchService(t)
	defer ctrl.Finish()

	match := &models.Match{ID: bson.NewObjectID(), MatchNumber: 5, Status: models.MatchStatusScheduled}
	mockMatch.EXPECT().FindByMatchNumber(5).Return(match, nil)
	mockPrediction.EXPECT().CountByMatchId(match.ID).Return(int64(12), nil)

	detail, err := svc.GetMatch(5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if detail.Match != match {
		t.Error("expected the stored match")
	}
	if detail.PredictionCount != 12 {
		t.Errorf("PredictionCount = %d, want 12", detail.PredictionCount)
	}
	if detail.Distribution != nil {
		t.Errorf("Distribution = %+v, want nil for unfinished match", detail.Distribution)
	}
}

func TestGetMatch_FinishedIncludesDistribution(t *testing.T) {
	ctrl, mockMatch, mockPrediction, svc := setupMatchService(t)
	defer ctrl.Finish()

	match := &models.Match{ID: bson.NewObjectID(), MatchNumber: 1, Status: models.MatchStatusFinished}
	distribution := &models.PredictionDistribution{MatchID: match.ID.Hex(), Total: 10, HomeWin: 6, Draw: 3, AwayWin: 1}
	mockMatch.EXPECT().FindByMatchNumber(1).Return(match, nil)
	mockPrediction.EXPECT().CountByMatchId(match.ID).Return(int64(10), nil)
	mockPrediction.EXPECT().GetDistribution(match.ID).Return(distribution, nil)

	detail, err := svc.GetMatch(1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if detail.Distribution != distribution {
		t.Errorf("Distribution = %+v, want %+v", detail.Distribution, distribution)
	}
}

func TestGetMatch_InvalidNumber(t *testing.T) {
	ctrl, _, _, svc := setupMatchService(t)
	defer ctrl.Finish()

	_, err := svc.GetMatch(0)
	assertServiceErrorCode(t, err, svcerr.ErrValidation)
}

func TestGetMatch_NotFound(t *testing.T) {
	ctrl, mockMatch, _, svc := setupMatchService(t)
	defer ctrl.Finish()

	mockMatch.EXPECT().FindByMatchNumber(200).Return(nil, nil)

	_, err := svc.GetMatch(200)
	assertServiceErrorCode(t, err, svcerr.ErrNotFound)
}

func TestGetMatch_RepoErrors(t *testing.T) {
	match := &models.Match{ID: bson.NewObjectID(), MatchNumber: 1, Status: models.MatchStatusFinished}

	tests := []struct {
		name  string
		setup func(*repositories.MockMatchRepository, *repositories.MockPredictionRepository)
	}{
		{"find match", func(m *repositories.MockMatchRepository, _ *repositories.MockPredictionRepository) {
			m.EXPECT().FindByMatchNumber(1).Return(nil, errors.New("db error"))
		}},
		{"count predictions", func(m *repositories.MockMatchRepository, p *repositories.MockPredictionRepository) {
			m.EXPECT().FindByMatchNumber(1).Return(match, nil)
			p.EXPECT().CountByMatchId(match.ID).Return(int64(0), errors.New("db error"))
		}},
		{"distribution", func(m *repositories.MockMatchRepository, p *repositories.MockPredictionRepository) {
			m.EXPECT().FindByMatchNumber(1).Return(match, nil)
			p.EXPECT().CountByMatchId(match.ID).Return(int64(3), nil)
			p.EXPECT().GetDistribution(match.ID).Return(nil, errors.New("db error"))
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl, mockMatch, mockPrediction, svc := setupMatchService(t)
			defer ctrl.Finish()
			tt.setup(mockMatch, mockPrediction)

			_, err := svc.GetMatch(1)
			assertServiceErrorCode(t, err, svcerr.ErrInternal)
		})
	}
}
