//go:generate mockgen -source=match_sync_service.go -destination=match_sync_service_mock.go -package=services

package services

import (
	"context"
	"log/slog"
	"sort"

	svcerr "github.com/lauralesteves/copa-guru-backend/internal/middlewares"
	"github.com/lauralesteves/copa-guru-backend/internal/models"
	"github.com/lauralesteves/copa-guru-backend/internal/repositories"
	"github.com/lauralesteves/copa-guru-backend/internal/services/external/football_data"
)

// MatchSyncService imports the World Cup schedule from football-data.org.
type MatchSyncService interface {
	SyncMatches(ctx context.Context) (*models.MatchSyncResult, error)
}

type matchSyncService struct {
	client    football_data.FootballDataClient
	matchRepo repositories.MatchRepository
}

func NewMatchSyncService(client football_data.FootballDataClient, matchRepo repositories.MatchRepository) MatchSyncService {
	return &matchSyncService{client: client, matchRepo: matchRepo}
}

// SyncMatches fetches every World Cup match and writes kickoff, stadium,
// status, teams, group and stage to MongoDB.
//
// The API has no FIFA match number, while the collection is keyed by it (the
// seed creates the 104 matches without externalId). So each API match is
// linked to a stored match, in this order:
//  1. the match that already has its externalId;
//  2. an unlinked match of the same stage with the same two teams;
//  3. an unlinked match of the same stage with the same kickoff.
//
// A link is only made when exactly one stored match of the stage fits, so
// simultaneous kickoffs are only ever linked by teams. Once linked, the
// externalId is stored and later runs update by it. API matches that cannot
// be linked are skipped and logged, never inserted, so a schedule change
// cannot create duplicates. Only on an empty collection are the matches
// inserted, numbered by kickoff.
//
// Scores and the FINISHED status are left to sync_results, which also scores
// the predictions: this sync never writes goals, never marks a match FINISHED
// (a new one starts SCHEDULED) and never changes a FINISHED match's status.
func (s *matchSyncService) SyncMatches(ctx context.Context) (*models.MatchSyncResult, error) {
	external, err := s.client.GetWorldCupMatches(ctx)
	if err != nil {
		slog.Error("failed to fetch matches from football-data", "error", err)
		return nil, svcerr.NewInternalError("failed to fetch matches", err)
	}
	result := &models.MatchSyncResult{Fetched: len(external)}

	incoming := make([]*models.Match, 0, len(external))
	for _, e := range external {
		m, err := e.ToMatch()
		if err != nil {
			slog.Warn("skipping football-data match", "externalId", e.ID, "error", err)
			result.Skipped++
			continue
		}
		incoming = append(incoming, m)
	}

	stored, err := s.matchRepo.FindAll(models.MatchFilters{})
	if err != nil {
		slog.Error("failed to list matches", "error", err)
		return nil, svcerr.NewInternalError("failed to list matches", err)
	}

	writes, unlinked := linkMatches(incoming, stored)
	if len(stored) == 0 {
		writes = append(writes, numberNewMatches(unlinked)...)
	} else {
		for _, m := range unlinked {
			slog.Warn("no stored match to link football-data match to",
				"externalId", m.ExternalID, "stage", m.Stage,
				"team1", m.Team1, "team2", m.Team2, "date", m.Date)
		}
		result.Skipped += len(unlinked)
	}

	inserted, updated, err := s.matchRepo.BulkSyncExternal(writes)
	if err != nil {
		slog.Error("failed to write synced matches", "error", err)
		return nil, svcerr.NewInternalError("failed to write synced matches", err)
	}
	result.Inserted, result.Updated = inserted, updated

	slog.Info("matches synced",
		"fetched", result.Fetched,
		"inserted", result.Inserted,
		"updated", result.Updated,
		"skipped", result.Skipped)
	return result, nil
}

// linkMatches pairs each incoming match with a stored one (see SyncMatches)
// and returns the writes for the linked matches and the incoming matches
// left without a pair.
func linkMatches(incoming, stored []*models.Match) ([]*models.Match, []*models.Match) {
	byExternalID := make(map[string]*models.Match, len(stored))
	free := make(map[*models.Match]bool, len(stored))
	for _, m := range stored {
		if m.ExternalID != "" {
			byExternalID[m.ExternalID] = m
		} else {
			free[m] = true
		}
	}

	writes := make([]*models.Match, 0, len(incoming))
	link := func(in, st *models.Match) {
		delete(free, st)
		writes = append(writes, toSyncWrite(in, st))
	}

	pending := make([]*models.Match, 0)
	for _, in := range incoming {
		if st, ok := byExternalID[in.ExternalID]; ok {
			link(in, st)
		} else {
			pending = append(pending, in)
		}
	}

	pending = linkUnique(pending, stored, free, link, sameTeams)
	pending = linkUnique(pending, stored, free, link, sameKickoff)
	return writes, pending
}

// linkUnique links every pending match that fits exactly one stored match of
// the same stage, when that match is still free, and returns the ones still
// pending. Claimed matches count as candidates too, so simultaneous kickoffs
// are never resolved by elimination.
func linkUnique(pending, stored []*models.Match, free map[*models.Match]bool,
	link func(in, st *models.Match), fits func(in, st *models.Match) bool) []*models.Match {
	left := make([]*models.Match, 0, len(pending))
	for _, in := range pending {
		var found *models.Match
		count := 0
		for _, st := range stored {
			if st.Stage == in.Stage && fits(in, st) {
				found = st
				count++
			}
		}
		if count == 1 && free[found] {
			link(in, found)
		} else {
			left = append(left, in)
		}
	}
	return left
}

func sameTeams(in, st *models.Match) bool {
	if in.Team1 == "" || in.Team2 == "" {
		return false
	}
	return (in.Team1 == st.Team1 && in.Team2 == st.Team2) ||
		(in.Team1 == st.Team2 && in.Team2 == st.Team1)
}

func sameKickoff(in, st *models.Match) bool {
	return in.Date.Equal(st.Date)
}

// toSyncWrite turns an incoming match into the write of its stored pair:
// same _id and match number, no goals and no move into or out of FINISHED.
func toSyncWrite(in, st *models.Match) *models.Match {
	w := withoutResult(in)
	w.ID = st.ID
	w.MatchNumber = st.MatchNumber
	if st.Status == models.MatchStatusFinished {
		w.Status = ""
	}
	return w
}

// numberNewMatches numbers matches for a first import into an empty
// collection, in kickoff order.
func numberNewMatches(matches []*models.Match) []*models.Match {
	writes := make([]*models.Match, 0, len(matches))
	for _, m := range matches {
		writes = append(writes, withoutResult(m))
	}
	sort.SliceStable(writes, func(i, j int) bool {
		if !writes[i].Date.Equal(writes[j].Date) {
			return writes[i].Date.Before(writes[j].Date)
		}
		return writes[i].ExternalID < writes[j].ExternalID
	})
	for i, w := range writes {
		w.MatchNumber = i + 1
	}
	return writes
}

// withoutResult copies m without goals and without the FINISHED status,
// which belong to sync_results.
func withoutResult(m *models.Match) *models.Match {
	w := *m
	w.Goals1, w.Goals2 = nil, nil
	if w.Status == models.MatchStatusFinished {
		w.Status = ""
	}
	return &w
}
