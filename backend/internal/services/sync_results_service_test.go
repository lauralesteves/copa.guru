package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/lauralesteves/copa-guru-backend/internal/models"
	"github.com/lauralesteves/copa-guru-backend/internal/repositories"
	"github.com/lauralesteves/copa-guru-backend/internal/services/external/football_data"
	"github.com/lauralesteves/copa-guru-backend/internal/services/external/scores_trigger"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.uber.org/mock/gomock"
)

var syncNow = time.Date(2026, 6, 15, 18, 0, 0, 0, time.UTC)

type syncResultsMocks struct {
	repo    *repositories.MockMatchRepository
	client  *football_data.MockFootballDataClient
	trigger *scores_trigger.MockScoresTrigger
}

func setupSyncResultsService(t *testing.T) (*syncResultsMocks, SyncResultsService) {
	ctrl := gomock.NewController(t)
	m := &syncResultsMocks{
		repo:    repositories.NewMockMatchRepository(ctrl),
		client:  football_data.NewMockFootballDataClient(ctrl),
		trigger: scores_trigger.NewMockScoresTrigger(ctrl),
	}
	svc := NewSyncResultsService(m.repo, m.client, m.trigger, func() time.Time { return syncNow })
	return m, svc
}

func activeStatuses() []models.MatchStatus {
	return []models.MatchStatus{models.MatchStatusScheduled, models.MatchStatusLive}
}

func localMatch(number int, status models.MatchStatus, date time.Time, goals1, goals2 *int) *models.Match {
	return &models.Match{
		ID:          bson.NewObjectID(),
		MatchNumber: number,
		Team1:       "BRA",
		Team2:       "ARG",
		Goals1:      goals1,
		Goals2:      goals2,
		Date:        date,
		Stage:       models.StageGroup,
		Status:      status,
	}
}

func externalMatch(id int, status string, home, away *int) *football_data.ExternalMatch {
	group := "GROUP_A"
	return &football_data.ExternalMatch{
		ID:       id,
		UTCDate:  syncNow.Add(-time.Hour),
		Status:   status,
		Stage:    "GROUP_STAGE",
		Group:    &group,
		HomeTeam: football_data.ExternalTeam{TLA: "BRA"},
		AwayTeam: football_data.ExternalTeam{TLA: "ARG"},
		Score: football_data.Score{
			Duration: "REGULAR",
			FullTime: football_data.ScorePair{Home: home, Away: away},
		},
	}
}

// expectActive makes the early-return check pass with a LIVE match.
func expectActive(m *syncResultsMocks) {
	m.repo.EXPECT().FindByStatus(activeStatuses()).
		Return([]*models.Match{localMatch(1, models.MatchStatusLive, syncNow.Add(-time.Hour), intPtr(0), intPtr(0))}, nil)
}

// --- early return ---

func TestSyncResults_NoActiveMatches_Skips(t *testing.T) {
	m, svc := setupSyncResultsService(t)

	m.repo.EXPECT().FindByStatus(activeStatuses()).Return([]*models.Match{
		localMatch(1, models.MatchStatusScheduled, syncNow.Add(-OverdueScheduledWindow-time.Minute), nil, nil), // overdue beyond the window
		localMatch(2, models.MatchStatusScheduled, syncNow.AddDate(0, 0, 1), nil, nil),                         // tomorrow
	}, nil)
	// no API call expected

	summary, err := svc.SyncResults(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !summary.Skipped {
		t.Error("Skipped = false, want true")
	}
}

func TestSyncResults_ScheduledTodayOrOverdue_Runs(t *testing.T) {
	for name, date := range map[string]time.Time{
		"start of day": time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC),
		"end of day":   time.Date(2026, 6, 15, 23, 59, 0, 0, time.UTC),
		"other zone":   time.Date(2026, 6, 15, 20, 0, 0, 0, time.FixedZone("BRT", -3*3600)), // 23:00 UTC
		"yesterday":    syncNow.AddDate(0, 0, -1),                                           // overdue, result not synced
		"window edge":  syncNow.Add(-OverdueScheduledWindow),                                // oldest overdue still active
	} {
		t.Run(name, func(t *testing.T) {
			m, svc := setupSyncResultsService(t)
			m.repo.EXPECT().FindByStatus(activeStatuses()).
				Return([]*models.Match{localMatch(1, models.MatchStatusScheduled, date, nil, nil)}, nil)
			m.client.EXPECT().GetMatchesByStatus(gomock.Any(), syncResultsExternalStatuses).Return(nil, nil)

			summary, err := svc.SyncResults(context.Background())
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if summary.Skipped {
				t.Error("Skipped = true, want false")
			}
		})
	}
}

func TestSyncResults_FindActiveError(t *testing.T) {
	m, svc := setupSyncResultsService(t)
	m.repo.EXPECT().FindByStatus(activeStatuses()).Return(nil, errors.New("db error"))

	if _, err := svc.SyncResults(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestSyncResults_APIError(t *testing.T) {
	m, svc := setupSyncResultsService(t)
	expectActive(m)
	m.client.EXPECT().GetMatchesByStatus(gomock.Any(), gomock.Any()).Return(nil, errors.New("429"))

	if _, err := svc.SyncResults(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

// --- updates ---

func TestSyncResults_LiveScoreUpdated(t *testing.T) {
	m, svc := setupSyncResultsService(t)
	expectActive(m)

	local := localMatch(7, models.MatchStatusScheduled, syncNow.Add(-time.Hour), nil, nil)
	m.client.EXPECT().GetMatchesByStatus(gomock.Any(), gomock.Any()).
		Return([]*football_data.ExternalMatch{externalMatch(100, football_data.ExternalStatusInPlay, intPtr(1), intPtr(0))}, nil)
	m.repo.EXPECT().FindByExternalID("100").Return(local, nil)
	m.repo.EXPECT().UpdateResult(7, 1, 0, models.MatchStatusLive).Return(nil)
	// no trigger expected

	summary, err := svc.SyncResults(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if summary.Fetched != 1 || summary.Updated != 1 || len(summary.Finished) != 0 {
		t.Errorf("summary = %+v, want 1 fetched, 1 updated, none finished", summary)
	}
}

func TestSyncResults_LiveWithoutScoreStartsAtZero(t *testing.T) {
	m, svc := setupSyncResultsService(t)
	expectActive(m)

	local := localMatch(7, models.MatchStatusScheduled, syncNow, nil, nil)
	m.client.EXPECT().GetMatchesByStatus(gomock.Any(), gomock.Any()).
		Return([]*football_data.ExternalMatch{externalMatch(100, football_data.ExternalStatusInPlay, nil, nil)}, nil)
	m.repo.EXPECT().FindByExternalID("100").Return(local, nil)
	m.repo.EXPECT().UpdateResult(7, 0, 0, models.MatchStatusLive).Return(nil)

	if _, err := svc.SyncResults(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSyncResults_FinishedTriggersScoring(t *testing.T) {
	m, svc := setupSyncResultsService(t)
	expectActive(m)

	local := localMatch(7, models.MatchStatusLive, syncNow.Add(-2*time.Hour), intPtr(2), intPtr(1))
	m.client.EXPECT().GetMatchesByStatus(gomock.Any(), gomock.Any()).
		Return([]*football_data.ExternalMatch{externalMatch(100, football_data.ExternalStatusFinished, intPtr(2), intPtr(1))}, nil)
	m.repo.EXPECT().FindByExternalID("100").Return(local, nil)
	m.repo.EXPECT().UpdateResult(7, 2, 1, models.MatchStatusFinished).Return(nil)
	m.trigger.EXPECT().Trigger(gomock.Any(), local.ID.Hex()).Return(nil)

	summary, err := svc.SyncResults(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if summary.ScoringTriggered != 1 || len(summary.Finished) != 1 || summary.Finished[0] != 7 {
		t.Errorf("summary = %+v, want match 7 finished and scored", summary)
	}
}

func TestSyncResults_FinishedScoreCorrectionTriggersScoring(t *testing.T) {
	m, svc := setupSyncResultsService(t)
	expectActive(m)

	local := localMatch(7, models.MatchStatusFinished, syncNow.Add(-3*time.Hour), intPtr(2), intPtr(1))
	m.client.EXPECT().GetMatchesByStatus(gomock.Any(), gomock.Any()).
		Return([]*football_data.ExternalMatch{externalMatch(100, football_data.ExternalStatusFinished, intPtr(2), intPtr(2))}, nil)
	m.repo.EXPECT().FindByExternalID("100").Return(local, nil)
	m.repo.EXPECT().UpdateResult(7, 2, 2, models.MatchStatusFinished).Return(nil)
	m.trigger.EXPECT().Trigger(gomock.Any(), local.ID.Hex()).Return(nil)

	if _, err := svc.SyncResults(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSyncResults_UnchangedIsNotUpdated(t *testing.T) {
	m, svc := setupSyncResultsService(t)
	expectActive(m)

	local := localMatch(7, models.MatchStatusFinished, syncNow.AddDate(0, 0, -2), intPtr(3), intPtr(0))
	m.client.EXPECT().GetMatchesByStatus(gomock.Any(), gomock.Any()).
		Return([]*football_data.ExternalMatch{externalMatch(100, football_data.ExternalStatusFinished, intPtr(3), intPtr(0))}, nil)
	m.repo.EXPECT().FindByExternalID("100").Return(local, nil)
	// no UpdateResult nor Trigger expected

	summary, err := svc.SyncResults(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if summary.Updated != 0 {
		t.Errorf("Updated = %d, want 0", summary.Updated)
	}
}

func TestSyncResults_FinishedNeverGoesBackToLive(t *testing.T) {
	m, svc := setupSyncResultsService(t)
	expectActive(m)

	local := localMatch(7, models.MatchStatusFinished, syncNow, intPtr(1), intPtr(1))
	m.client.EXPECT().GetMatchesByStatus(gomock.Any(), gomock.Any()).
		Return([]*football_data.ExternalMatch{externalMatch(100, football_data.ExternalStatusPaused, intPtr(1), intPtr(0))}, nil)
	m.repo.EXPECT().FindByExternalID("100").Return(local, nil)

	summary, err := svc.SyncResults(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if summary.Updated != 0 {
		t.Errorf("Updated = %d, want 0", summary.Updated)
	}
}

// --- skipped matches ---

func TestSyncResults_SkipsNotFoundAndInvalid(t *testing.T) {
	m, svc := setupSyncResultsService(t)
	expectActive(m)

	unknownStage := externalMatch(300, football_data.ExternalStatusFinished, intPtr(1), intPtr(0))
	unknownStage.Stage = "PLAYOFFS"

	m.client.EXPECT().GetMatchesByStatus(gomock.Any(), gomock.Any()).Return([]*football_data.ExternalMatch{
		externalMatch(100, football_data.ExternalStatusFinished, intPtr(1), intPtr(0)),
		externalMatch(200, football_data.ExternalStatusFinished, nil, nil),
		unknownStage,
	}, nil)
	m.repo.EXPECT().FindByExternalID("100").Return(nil, nil)

	summary, err := svc.SyncResults(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if summary.NotFound != 1 || summary.Invalid != 2 || summary.Updated != 0 {
		t.Errorf("summary = %+v, want 1 not found, 2 invalid, 0 updated", summary)
	}
}

// --- errors ---

func TestSyncResults_FindByExternalIDError(t *testing.T) {
	m, svc := setupSyncResultsService(t)
	expectActive(m)
	m.client.EXPECT().GetMatchesByStatus(gomock.Any(), gomock.Any()).
		Return([]*football_data.ExternalMatch{externalMatch(100, football_data.ExternalStatusFinished, intPtr(1), intPtr(0))}, nil)
	m.repo.EXPECT().FindByExternalID("100").Return(nil, errors.New("db error"))

	if _, err := svc.SyncResults(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestSyncResults_UpdateError(t *testing.T) {
	m, svc := setupSyncResultsService(t)
	expectActive(m)

	local := localMatch(7, models.MatchStatusLive, syncNow, intPtr(0), intPtr(0))
	m.client.EXPECT().GetMatchesByStatus(gomock.Any(), gomock.Any()).
		Return([]*football_data.ExternalMatch{externalMatch(100, football_data.ExternalStatusFinished, intPtr(1), intPtr(0))}, nil)
	m.repo.EXPECT().FindByExternalID("100").Return(local, nil)
	m.repo.EXPECT().UpdateResult(7, 1, 0, models.MatchStatusFinished).Return(errors.New("db error"))
	// no trigger when the result was not saved

	if _, err := svc.SyncResults(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestSyncResults_TriggerErrorKeepsSyncingAndFails(t *testing.T) {
	m, svc := setupSyncResultsService(t)
	expectActive(m)

	first := localMatch(7, models.MatchStatusLive, syncNow, intPtr(0), intPtr(0))
	second := localMatch(8, models.MatchStatusLive, syncNow, intPtr(0), intPtr(0))
	m.client.EXPECT().GetMatchesByStatus(gomock.Any(), gomock.Any()).Return([]*football_data.ExternalMatch{
		externalMatch(100, football_data.ExternalStatusFinished, intPtr(1), intPtr(0)),
		externalMatch(101, football_data.ExternalStatusFinished, intPtr(0), intPtr(2)),
	}, nil)
	m.repo.EXPECT().FindByExternalID("100").Return(first, nil)
	m.repo.EXPECT().FindByExternalID("101").Return(second, nil)
	m.repo.EXPECT().UpdateResult(7, 1, 0, models.MatchStatusFinished).Return(nil)
	m.repo.EXPECT().UpdateResult(8, 0, 2, models.MatchStatusFinished).Return(nil)
	m.trigger.EXPECT().Trigger(gomock.Any(), first.ID.Hex()).Return(errors.New("throttled"))
	m.trigger.EXPECT().Trigger(gomock.Any(), second.ID.Hex()).Return(nil)

	summary, err := svc.SyncResults(context.Background())
	if !errors.Is(err, ErrScoringTrigger) {
		t.Fatalf("err = %v, want ErrScoringTrigger", err)
	}
	if summary.Updated != 2 || summary.ScoringTriggered != 1 || summary.ScoringFailed != 1 {
		t.Errorf("summary = %+v, want 2 updated, 1 triggered, 1 failed", summary)
	}
}
