// Command rebuild_leaderboard is the worker that recomputes the ranking from
// every scored prediction (see LeaderboardService). It is invoked
// asynchronously by calculate_scores with {"matchId": "<hex>"} and daily by an
// EventBridge schedule, as a safety net. It can be run manually with {}.
package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/lauralesteves/copa-guru-backend/internal/config"
	"github.com/lauralesteves/copa-guru-backend/internal/repositories"
	"github.com/lauralesteves/copa-guru-backend/internal/services"
	"github.com/lauralesteves/copa-guru-backend/internal/services/external/leaderboard_trigger"
)

// event covers both triggers. Its fields are only logged: the rebuild is
// always complete, whatever caused it.
type event struct {
	leaderboard_trigger.Payload
	// Source is "aws.events" when the run comes from the schedule.
	Source string `json:"source"`
}

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	db := config.SetupMongo()
	svc := services.NewLeaderboardService(repositories.NewLeaderboardRepository(db), repositories.NewPredictionRepository(db))

	lambda.Start(newHandler(svc))
}

// newHandler returns errors to Lambda so the asynchronous invocation is
// retried. A retry is safe: the ranking is recomputed from scratch.
func newHandler(svc services.LeaderboardService) func(context.Context, event) error {
	return func(_ context.Context, ev event) error {
		slog.Info("rebuild_leaderboard started", "matchId", ev.MatchID, "source", ev.Source)
		if err := svc.RebuildLeaderboard(); err != nil {
			slog.Error("rebuild_leaderboard failed", "matchId", ev.MatchID, "source", ev.Source, "error", err)
			return err
		}
		return nil
	}
}
