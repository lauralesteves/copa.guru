//go:generate mockgen -source=sync_results_service.go -destination=sync_results_service_mock.go -package=services

package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/lauralesteves/copa-guru-backend/internal/models"
	"github.com/lauralesteves/copa-guru-backend/internal/repositories"
	"github.com/lauralesteves/copa-guru-backend/internal/services/external/football_data"
	"github.com/lauralesteves/copa-guru-backend/internal/services/external/scores_trigger"
)

// ErrScoringTrigger is returned (wrapped) when a match was saved as FINISHED
// but its score calculation could not be started.
var ErrScoringTrigger = errors.New("failed to trigger score calculation")

// OverdueScheduledWindow is how far back a match still SCHEDULED after its
// kickoff keeps the worker active, waiting for its result.
const OverdueScheduledWindow = 7 * 24 * time.Hour

// syncResultsExternalStatuses are the football-data.org statuses fetched on
// each run: matches in play and finished ones.
var syncResultsExternalStatuses = []string{
	football_data.ExternalStatusLive,
	football_data.ExternalStatusInPlay,
	football_data.ExternalStatusPaused,
	football_data.ExternalStatusFinished,
}

type SyncResultsService interface {
	// SyncResults updates the score and status of the local matches from the
	// API. It returns early, without calling the API, unless a match is
	// SCHEDULED for today (UTC) or LIVE.
	SyncResults(ctx context.Context) (*models.SyncResultsSummary, error)
}

type syncResultsService struct {
	matchRepo repositories.MatchRepository
	client    football_data.FootballDataClient
	trigger   scores_trigger.ScoresTrigger
	now       func() time.Time
}

// NewSyncResultsService builds the service. now is the clock used to tell
// which day is today; nil means time.Now.
func NewSyncResultsService(
	matchRepo repositories.MatchRepository,
	client football_data.FootballDataClient,
	trigger scores_trigger.ScoresTrigger,
	now func() time.Time,
) SyncResultsService {
	if now == nil {
		now = time.Now
	}
	return &syncResultsService{matchRepo: matchRepo, client: client, trigger: trigger, now: now}
}

func (s *syncResultsService) SyncResults(ctx context.Context) (*models.SyncResultsSummary, error) {
	summary := &models.SyncResultsSummary{}

	active, err := s.hasActiveMatches()
	if err != nil {
		return nil, err
	}
	if !active {
		summary.Skipped = true
		return summary, nil
	}

	external, err := s.client.GetMatchesByStatus(ctx, syncResultsExternalStatuses)
	if err != nil {
		return nil, fmt.Errorf("fetch matches: %w", err)
	}
	summary.Fetched = len(external)

	for _, e := range external {
		if err := s.syncMatch(ctx, e, summary); err != nil {
			return summary, err
		}
	}

	if summary.ScoringFailed > 0 {
		return summary, fmt.Errorf("%w for %d match(es)", ErrScoringTrigger, summary.ScoringFailed)
	}
	return summary, nil
}

// hasActiveMatches reports whether a match is LIVE, SCHEDULED for today
// (UTC) or SCHEDULED with a kickoff in the last OverdueScheduledWindow. The
// overdue ones are matches whose result was never synced (e.g. the API failed
// while they were played, or sync_matches stored them before they finished);
// the window keeps a postponed match left SCHEDULED from polling forever.
func (s *syncResultsService) hasActiveMatches() (bool, error) {
	matches, err := s.matchRepo.FindByStatus([]models.MatchStatus{
		models.MatchStatusScheduled,
		models.MatchStatusLive,
	})
	if err != nil {
		return false, fmt.Errorf("find active matches: %w", err)
	}

	now := s.now().UTC()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	endOfDay := startOfDay.AddDate(0, 0, 1)
	overdueFrom := now.Add(-OverdueScheduledWindow)

	for _, m := range matches {
		if m.Status == models.MatchStatusLive {
			return true, nil
		}
		date := m.Date.UTC()
		if !date.Before(overdueFrom) && date.Before(endOfDay) {
			return true, nil
		}
	}
	return false, nil
}

// syncMatch applies one API match to its local match. Problems with a single
// match are logged and counted; only repository errors abort the run.
func (s *syncResultsService) syncMatch(ctx context.Context, e *football_data.ExternalMatch, summary *models.SyncResultsSummary) error {
	incoming, err := e.ToMatch()
	if err != nil {
		summary.Invalid++
		slog.Warn("skipping match with unknown data", "externalId", e.ID, "error", err)
		return nil
	}
	if incoming.Goals1 == nil || incoming.Goals2 == nil {
		// A match that has just kicked off may come without a score yet.
		if incoming.Status != models.MatchStatusLive {
			summary.Invalid++
			slog.Warn("skipping match without score", "externalId", incoming.ExternalID, "status", incoming.Status)
			return nil
		}
		zero1, zero2 := 0, 0
		incoming.Goals1, incoming.Goals2 = &zero1, &zero2
	}

	local, err := s.matchRepo.FindByExternalID(incoming.ExternalID)
	if err != nil {
		return fmt.Errorf("find match %s: %w", incoming.ExternalID, err)
	}
	if local == nil {
		summary.NotFound++
		slog.Warn("skipping match not found locally", "externalId", incoming.ExternalID,
			"team1", incoming.Team1, "team2", incoming.Team2)
		return nil
	}

	goals1, goals2 := *incoming.Goals1, *incoming.Goals2
	sameScore := local.Goals1 != nil && local.Goals2 != nil &&
		*local.Goals1 == goals1 && *local.Goals2 == goals2

	if local.Status == incoming.Status && sameScore {
		return nil
	}
	// A FINISHED match (possibly set by an admin) never goes back to LIVE.
	if local.Status == models.MatchStatusFinished && incoming.Status != models.MatchStatusFinished {
		slog.Warn("ignoring status regression of finished match", "matchNumber", local.MatchNumber,
			"externalId", incoming.ExternalID, "status", incoming.Status)
		return nil
	}

	if err := s.matchRepo.UpdateResult(local.MatchNumber, goals1, goals2, incoming.Status); err != nil {
		return fmt.Errorf("update match %d: %w", local.MatchNumber, err)
	}
	summary.Updated++
	slog.Info("match result updated", "matchNumber", local.MatchNumber, "externalId", incoming.ExternalID,
		"goals1", goals1, "goals2", goals2, "previousStatus", local.Status, "status", incoming.Status)

	if incoming.Status != models.MatchStatusFinished {
		return nil
	}

	summary.Finished = append(summary.Finished, local.MatchNumber)
	if err := s.trigger.Trigger(ctx, local.ID.Hex()); err != nil {
		summary.ScoringFailed++
		slog.Error("failed to trigger score calculation", "matchNumber", local.MatchNumber,
			"matchId", local.ID.Hex(), "error", err)
		return nil
	}
	summary.ScoringTriggered++
	slog.Info("score calculation triggered", "matchNumber", local.MatchNumber, "matchId", local.ID.Hex())
	return nil
}
