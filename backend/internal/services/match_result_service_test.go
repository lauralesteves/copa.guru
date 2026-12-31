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

type matchResultMocks struct {
	match       *repositories.MockMatchRepository
	scoring     *MockScoringService
	leaderboard *MockLeaderboardService
}

func setupMatchResultService(t *testing.T) (*matchResultMocks, MatchResultService) {
	ctrl := gomock.NewController(t)
	mocks := &matchResultMocks{
		match:       repositories.NewMockMatchRepository(ctrl),
		scoring:     NewMockScoringService(ctrl),
		leaderboard: NewMockLeaderboardService(ctrl),
	}
	return mocks, NewMatchResultService(mocks.match, mocks.scoring, mocks.leaderboard)
}

func finishedMatch(number, goals1, goals2 int) *models.Match {
	return &models.Match{
		ID:          bson.NewObjectID(),
		MatchNumber: number,
		Goals1:      intPtr(goals1),
		Goals2:      intPtr(goals2),
		Status:      models.MatchStatusFinished,
	}
}

func TestUpdateResult_Finished(t *testing.T) {
	mocks, svc := setupMatchResultService(t)

	updated := finishedMatch(1, 2, 1)
	gomock.InOrder(
		mocks.match.EXPECT().UpdateResult(1, 2, 1, models.MatchStatusFinished).Return(nil),
		mocks.match.EXPECT().FindByMatchNumber(1).Return(updated, nil),
	)

	outcome, err := svc.UpdateResult(1, models.MatchResultUpdate{
		Goals1: intPtr(2), Goals2: intPtr(1), Status: models.MatchStatusFinished,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if outcome.Match != updated {
		t.Errorf("Match = %v, want the reloaded match", outcome.Match)
	}
	if outcome.Score != nil {
		t.Errorf("Score = %v, want nil without recalculate", outcome.Score)
	}
}

func TestUpdateResult_NormalizesStatus(t *testing.T) {
	mocks, svc := setupMatchResultService(t)

	mocks.match.EXPECT().UpdateResult(5, 0, 0, models.MatchStatusLive).Return(nil)
	mocks.match.EXPECT().FindByMatchNumber(5).Return(&models.Match{MatchNumber: 5}, nil)

	_, err := svc.UpdateResult(5, models.MatchResultUpdate{
		Goals1: intPtr(0), Goals2: intPtr(0), Status: " live ",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUpdateResult_StatusWithoutScoreClearsGoals(t *testing.T) {
	for _, status := range []models.MatchStatus{models.MatchStatusScheduled, models.MatchStatusPostponed, models.MatchStatusCancelled} {
		t.Run(string(status), func(t *testing.T) {
			mocks, svc := setupMatchResultService(t)

			mocks.match.EXPECT().UpdateStatus(7, status).Return(nil)
			mocks.match.EXPECT().FindByMatchNumber(7).Return(&models.Match{MatchNumber: 7, Status: status}, nil)

			outcome, err := svc.UpdateResult(7, models.MatchResultUpdate{Status: status})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if outcome.Match.Status != status {
				t.Errorf("Status = %s, want %s", outcome.Match.Status, status)
			}
		})
	}
}

func TestUpdateResult_Recalculate(t *testing.T) {
	mocks, svc := setupMatchResultService(t)

	updated := finishedMatch(3, 1, 1)
	score := &models.ScoreResult{Total: 10, ExactScores: 2, CorrectResults: 3}
	gomock.InOrder(
		mocks.match.EXPECT().UpdateResult(3, 1, 1, models.MatchStatusFinished).Return(nil),
		mocks.match.EXPECT().FindByMatchNumber(3).Return(updated, nil),
		mocks.scoring.EXPECT().ScoreMatch(updated.ID.Hex()).Return(score, nil),
		mocks.leaderboard.EXPECT().RebuildLeaderboard().Return(nil),
	)

	outcome, err := svc.UpdateResult(3, models.MatchResultUpdate{
		Goals1: intPtr(1), Goals2: intPtr(1), Status: models.MatchStatusFinished, Recalculate: true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if outcome.Score != score {
		t.Errorf("Score = %v, want %v", outcome.Score, score)
	}
}

func TestUpdateResult_RecalculateScoringError(t *testing.T) {
	mocks, svc := setupMatchResultService(t)

	updated := finishedMatch(3, 1, 0)
	mocks.match.EXPECT().UpdateResult(3, 1, 0, models.MatchStatusFinished).Return(nil)
	mocks.match.EXPECT().FindByMatchNumber(3).Return(updated, nil)
	mocks.scoring.EXPECT().ScoreMatch(updated.ID.Hex()).Return(nil, svcerr.NewInternalError("failed", errors.New("db down")))

	_, err := svc.UpdateResult(3, models.MatchResultUpdate{
		Goals1: intPtr(1), Goals2: intPtr(0), Status: models.MatchStatusFinished, Recalculate: true,
	})
	assertServiceErrorCode(t, err, svcerr.ErrInternal)
}

func TestUpdateResult_RecalculateLeaderboardError(t *testing.T) {
	mocks, svc := setupMatchResultService(t)

	updated := finishedMatch(3, 1, 0)
	mocks.match.EXPECT().UpdateResult(3, 1, 0, models.MatchStatusFinished).Return(nil)
	mocks.match.EXPECT().FindByMatchNumber(3).Return(updated, nil)
	mocks.scoring.EXPECT().ScoreMatch(updated.ID.Hex()).Return(&models.ScoreResult{}, nil)
	mocks.leaderboard.EXPECT().RebuildLeaderboard().Return(svcerr.NewInternalError("failed", errors.New("db down")))

	_, err := svc.UpdateResult(3, models.MatchResultUpdate{
		Goals1: intPtr(1), Goals2: intPtr(0), Status: models.MatchStatusFinished, Recalculate: true,
	})
	assertServiceErrorCode(t, err, svcerr.ErrInternal)
}

func TestUpdateResult_ValidationErrors(t *testing.T) {
	tests := []struct {
		name        string
		matchNumber int
		update      models.MatchResultUpdate
	}{
		{"invalid match number", 0, models.MatchResultUpdate{Goals1: intPtr(1), Goals2: intPtr(0), Status: models.MatchStatusFinished}},
		{"empty status", 1, models.MatchResultUpdate{Goals1: intPtr(1), Goals2: intPtr(0)}},
		{"unknown status", 1, models.MatchResultUpdate{Goals1: intPtr(1), Goals2: intPtr(0), Status: "DONE"}},
		{"finished without goals", 1, models.MatchResultUpdate{Status: models.MatchStatusFinished}},
		{"finished without goals2", 1, models.MatchResultUpdate{Goals1: intPtr(1), Status: models.MatchStatusFinished}},
		{"live without goals", 1, models.MatchResultUpdate{Status: models.MatchStatusLive}},
		{"negative goals", 1, models.MatchResultUpdate{Goals1: intPtr(-1), Goals2: intPtr(0), Status: models.MatchStatusFinished}},
		{"too many goals", 1, models.MatchResultUpdate{Goals1: intPtr(1), Goals2: intPtr(100), Status: models.MatchStatusFinished}},
		{"goals on scheduled", 1, models.MatchResultUpdate{Goals1: intPtr(1), Goals2: intPtr(0), Status: models.MatchStatusScheduled}},
		{"goal on cancelled", 1, models.MatchResultUpdate{Goals2: intPtr(0), Status: models.MatchStatusCancelled}},
		{"recalculate live", 1, models.MatchResultUpdate{Goals1: intPtr(1), Goals2: intPtr(0), Status: models.MatchStatusLive, Recalculate: true}},
		{"recalculate postponed", 1, models.MatchResultUpdate{Status: models.MatchStatusPostponed, Recalculate: true}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, svc := setupMatchResultService(t)

			_, err := svc.UpdateResult(tt.matchNumber, tt.update)
			assertServiceErrorCode(t, err, svcerr.ErrValidation)
		})
	}
}

func TestUpdateResult_Bounds(t *testing.T) {
	mocks, svc := setupMatchResultService(t)

	mocks.match.EXPECT().UpdateResult(1, 0, 99, models.MatchStatusFinished).Return(nil)
	mocks.match.EXPECT().FindByMatchNumber(1).Return(finishedMatch(1, 0, 99), nil)

	if _, err := svc.UpdateResult(1, models.MatchResultUpdate{
		Goals1: intPtr(0), Goals2: intPtr(99), Status: models.MatchStatusFinished,
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUpdateResult_NotFound(t *testing.T) {
	t.Run("update result", func(t *testing.T) {
		mocks, svc := setupMatchResultService(t)
		mocks.match.EXPECT().UpdateResult(999, 1, 0, models.MatchStatusFinished).Return(repositories.ErrMatchNotFound)

		_, err := svc.UpdateResult(999, models.MatchResultUpdate{
			Goals1: intPtr(1), Goals2: intPtr(0), Status: models.MatchStatusFinished,
		})
		assertServiceErrorCode(t, err, svcerr.ErrNotFound)
	})

	t.Run("update status", func(t *testing.T) {
		mocks, svc := setupMatchResultService(t)
		mocks.match.EXPECT().UpdateStatus(999, models.MatchStatusPostponed).Return(repositories.ErrMatchNotFound)

		_, err := svc.UpdateResult(999, models.MatchResultUpdate{Status: models.MatchStatusPostponed})
		assertServiceErrorCode(t, err, svcerr.ErrNotFound)
	})

	t.Run("reload", func(t *testing.T) {
		mocks, svc := setupMatchResultService(t)
		mocks.match.EXPECT().UpdateStatus(999, models.MatchStatusPostponed).Return(nil)
		mocks.match.EXPECT().FindByMatchNumber(999).Return(nil, nil)

		_, err := svc.UpdateResult(999, models.MatchResultUpdate{Status: models.MatchStatusPostponed})
		assertServiceErrorCode(t, err, svcerr.ErrNotFound)
	})
}

func TestUpdateResult_RepositoryErrors(t *testing.T) {
	t.Run("update", func(t *testing.T) {
		mocks, svc := setupMatchResultService(t)
		mocks.match.EXPECT().UpdateResult(1, 1, 0, models.MatchStatusFinished).Return(errors.New("db down"))

		_, err := svc.UpdateResult(1, models.MatchResultUpdate{
			Goals1: intPtr(1), Goals2: intPtr(0), Status: models.MatchStatusFinished,
		})
		assertServiceErrorCode(t, err, svcerr.ErrInternal)
	})

	t.Run("reload", func(t *testing.T) {
		mocks, svc := setupMatchResultService(t)
		mocks.match.EXPECT().UpdateResult(1, 1, 0, models.MatchStatusFinished).Return(nil)
		mocks.match.EXPECT().FindByMatchNumber(1).Return(nil, errors.New("db down"))

		_, err := svc.UpdateResult(1, models.MatchResultUpdate{
			Goals1: intPtr(1), Goals2: intPtr(0), Status: models.MatchStatusFinished,
		})
		assertServiceErrorCode(t, err, svcerr.ErrInternal)
	})
}
