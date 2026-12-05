package services

import (
	"context"
	"errors"
	"testing"
	"time"

	svcerr "github.com/lauralesteves/copa-guru-backend/internal/middlewares"
	"github.com/lauralesteves/copa-guru-backend/internal/models"
	"github.com/lauralesteves/copa-guru-backend/internal/repositories"
	"github.com/lauralesteves/copa-guru-backend/internal/services/external/football_data"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.uber.org/mock/gomock"
)

var syncKickoff = time.Date(2026, 6, 11, 19, 0, 0, 0, time.UTC)

func strPtr(v string) *string { return &v }

func externalMatch(id int, stage, status, home, away string, date time.Time) *football_data.ExternalMatch {
	e := &football_data.ExternalMatch{
		ID:       id,
		UTCDate:  date,
		Status:   status,
		Stage:    stage,
		Venue:    "Estadio Banorte",
		HomeTeam: football_data.ExternalTeam{TLA: home},
		AwayTeam: football_data.ExternalTeam{TLA: away},
	}
	if stage == "GROUP_STAGE" {
		e.Group = strPtr("GROUP_A")
	}
	return e
}

func storedMatch(number int, stage, team1, team2 string, date time.Time) *models.Match {
	return &models.Match{
		ID:          bson.NewObjectID(),
		MatchNumber: number,
		Team1:       team1,
		Team2:       team2,
		Date:        date,
		Stage:       stage,
		Status:      models.MatchStatusScheduled,
	}
}

func setupMatchSync(t *testing.T) (*football_data.MockFootballDataClient, *repositories.MockMatchRepository, MatchSyncService) {
	ctrl := gomock.NewController(t)
	client := football_data.NewMockFootballDataClient(ctrl)
	repo := repositories.NewMockMatchRepository(ctrl)
	return client, repo, NewMatchSyncService(client, repo)
}

// captureWrites records what SyncMatches hands to BulkSyncExternal.
func captureWrites(repo *repositories.MockMatchRepository, inserted, updated int) *[]*models.Match {
	var writes []*models.Match
	repo.EXPECT().BulkSyncExternal(gomock.Any()).DoAndReturn(func(m []*models.Match) (int, int, error) {
		writes = m
		return inserted, updated, nil
	})
	return &writes
}

func writeFor(t *testing.T, writes []*models.Match, externalID string) *models.Match {
	t.Helper()
	for _, w := range writes {
		if w.ExternalID == externalID {
			return w
		}
	}
	t.Fatalf("no write for externalId %s in %d writes", externalID, len(writes))
	return nil
}

func TestSyncMatches_LinksStoredMatches(t *testing.T) {
	client, repo, svc := setupMatchSync(t)

	linked := storedMatch(1, models.StageGroup, "MEX", "RSA", syncKickoff)
	linked.ExternalID = "100"
	byTeams := storedMatch(2, models.StageGroup, "KOR", "CZE", syncKickoff.Add(-time.Hour))
	byKickoff := storedMatch(73, models.StageRoundOf32, "2A", "2B", syncKickoff.Add(400*time.Hour))
	finished := storedMatch(3, models.StageGroup, "CAN", "BIH", syncKickoff.Add(24*time.Hour))
	finished.Status = models.MatchStatusFinished

	client.EXPECT().GetWorldCupMatches(gomock.Any()).Return([]*football_data.ExternalMatch{
		// Already linked: moved one hour, now live with a score.
		func() *football_data.ExternalMatch {
			e := externalMatch(100, "GROUP_STAGE", "IN_PLAY", "MEX", "RSA", syncKickoff.Add(time.Hour))
			e.Score.FullTime = football_data.ScorePair{Home: intPtr(1), Away: intPtr(0)}
			return e
		}(),
		// Linked by teams, in the other order, kickoff moved.
		externalMatch(101, "GROUP_STAGE", "TIMED", "CZE", "KOR", syncKickoff),
		// Undecided knockout slot: linked by kickoff.
		externalMatch(173, "LAST_32", "TIMED", "", "", syncKickoff.Add(400*time.Hour)),
		// Finished in the API: status left to sync_results.
		externalMatch(103, "GROUP_STAGE", "FINISHED", "CAN", "BIH", syncKickoff.Add(24*time.Hour)),
	}, nil)
	repo.EXPECT().FindAll(models.MatchFilters{}).Return([]*models.Match{linked, byTeams, byKickoff, finished}, nil)
	writes := captureWrites(repo, 0, 4)

	result, err := svc.SyncMatches(context.Background())
	if err != nil {
		t.Fatalf("SyncMatches() error: %v", err)
	}
	want := models.MatchSyncResult{Fetched: 4, Inserted: 0, Updated: 4, Skipped: 0}
	if *result != want {
		t.Errorf("result = %+v, want %+v", *result, want)
	}
	if len(*writes) != 4 {
		t.Fatalf("writes = %d, want 4", len(*writes))
	}

	w := writeFor(t, *writes, "100")
	if w.ID != linked.ID || w.MatchNumber != 1 || !w.Date.Equal(syncKickoff.Add(time.Hour)) {
		t.Errorf("linked write = %+v", w)
	}
	if w.Status != models.MatchStatusLive || w.Goals1 != nil || w.Goals2 != nil {
		t.Errorf("linked write status/goals = %s %v-%v, want LIVE without goals", w.Status, w.Goals1, w.Goals2)
	}

	w = writeFor(t, *writes, "101")
	if w.ID != byTeams.ID || w.MatchNumber != 2 || w.Stadium != "Estadio Banorte" || w.Group != "A" {
		t.Errorf("by-teams write = %+v", w)
	}

	w = writeFor(t, *writes, "173")
	if w.ID != byKickoff.ID || w.MatchNumber != 73 || w.Team1 != "" || w.Stage != models.StageRoundOf32 {
		t.Errorf("by-kickoff write = %+v", w)
	}

	w = writeFor(t, *writes, "103")
	if w.ID != finished.ID || w.Status != "" {
		t.Errorf("finished write = %+v, want empty status", w)
	}
}

func TestSyncMatches_SkipsAmbiguousAndUnknown(t *testing.T) {
	client, repo, svc := setupMatchSync(t)

	// Two simultaneous group matches with other teams: kickoff alone is ambiguous.
	stored := []*models.Match{
		storedMatch(1, models.StageGroup, "MEX", "RSA", syncKickoff),
		storedMatch(2, models.StageGroup, "KOR", "CZE", syncKickoff),
	}
	client.EXPECT().GetWorldCupMatches(gomock.Any()).Return([]*football_data.ExternalMatch{
		externalMatch(100, "GROUP_STAGE", "TIMED", "BRA", "MAR", syncKickoff),
		externalMatch(101, "GROUP_STAGE", "UNKNOWN", "MEX", "RSA", syncKickoff),
		externalMatch(102, "GROUP_STAGE", "TIMED", "KOR", "CZE", syncKickoff),
	}, nil)
	repo.EXPECT().FindAll(models.MatchFilters{}).Return(stored, nil)
	writes := captureWrites(repo, 0, 1)

	result, err := svc.SyncMatches(context.Background())
	if err != nil {
		t.Fatalf("SyncMatches() error: %v", err)
	}
	want := models.MatchSyncResult{Fetched: 3, Inserted: 0, Updated: 1, Skipped: 2}
	if *result != want {
		t.Errorf("result = %+v, want %+v", *result, want)
	}
	if len(*writes) != 1 || (*writes)[0].ExternalID != "102" || (*writes)[0].ID != stored[1].ID {
		t.Errorf("writes = %+v, want only 102 linked to match 2", *writes)
	}
}

func TestSyncMatches_EmptyCollectionInsertsNumbered(t *testing.T) {
	client, repo, svc := setupMatchSync(t)

	client.EXPECT().GetWorldCupMatches(gomock.Any()).Return([]*football_data.ExternalMatch{
		externalMatch(102, "GROUP_STAGE", "TIMED", "KOR", "CZE", syncKickoff.Add(2*time.Hour)),
		externalMatch(100, "GROUP_STAGE", "FINISHED", "MEX", "RSA", syncKickoff),
		externalMatch(101, "GROUP_STAGE", "TIMED", "CAN", "BIH", syncKickoff.Add(2*time.Hour)),
	}, nil)
	repo.EXPECT().FindAll(models.MatchFilters{}).Return([]*models.Match{}, nil)
	writes := captureWrites(repo, 3, 0)

	result, err := svc.SyncMatches(context.Background())
	if err != nil {
		t.Fatalf("SyncMatches() error: %v", err)
	}
	if result.Inserted != 3 || result.Skipped != 0 {
		t.Errorf("result = %+v, want 3 inserted", *result)
	}

	wantNumbers := map[string]int{"100": 1, "101": 2, "102": 3}
	for id, number := range wantNumbers {
		w := writeFor(t, *writes, id)
		if w.MatchNumber != number || !w.ID.IsZero() {
			t.Errorf("write %s = number %d, id %s, want number %d and no id", id, w.MatchNumber, w.ID.Hex(), number)
		}
	}
	if w := writeFor(t, *writes, "100"); w.Status != "" || w.Goals1 != nil {
		t.Errorf("finished match inserted with status %q goals %v, want none", w.Status, w.Goals1)
	}
}

func TestSyncMatches_Errors(t *testing.T) {
	boom := errors.New("boom")

	t.Run("client", func(t *testing.T) {
		client, _, svc := setupMatchSync(t)
		client.EXPECT().GetWorldCupMatches(gomock.Any()).Return(nil, boom)
		assertInternal(t, svc)
	})

	t.Run("find all", func(t *testing.T) {
		client, repo, svc := setupMatchSync(t)
		client.EXPECT().GetWorldCupMatches(gomock.Any()).Return(nil, nil)
		repo.EXPECT().FindAll(gomock.Any()).Return(nil, boom)
		assertInternal(t, svc)
	})

	t.Run("bulk write", func(t *testing.T) {
		client, repo, svc := setupMatchSync(t)
		client.EXPECT().GetWorldCupMatches(gomock.Any()).Return(nil, nil)
		repo.EXPECT().FindAll(gomock.Any()).Return([]*models.Match{}, nil)
		repo.EXPECT().BulkSyncExternal(gomock.Any()).Return(0, 0, boom)
		assertInternal(t, svc)
	})
}

func assertInternal(t *testing.T, svc MatchSyncService) {
	t.Helper()
	result, err := svc.SyncMatches(context.Background())
	if result != nil {
		t.Errorf("result = %+v, want nil", result)
	}
	var se *svcerr.ServiceError
	if !errors.As(err, &se) || se.Code != svcerr.ErrInternal {
		t.Errorf("error = %v, want internal service error", err)
	}
}
