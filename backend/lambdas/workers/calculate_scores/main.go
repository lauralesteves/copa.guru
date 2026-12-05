// Command calculate_scores is the worker that scores the predictions of a
// finished match and then starts the leaderboard rebuild (see
// CalculateScoresService). It is invoked asynchronously by sync_results with
// {"matchId": "<hex>"}, or manually with {"matchNumber": N}.
package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	awslambda "github.com/aws/aws-sdk-go-v2/service/lambda"
	"github.com/lauralesteves/copa-guru-backend/internal/config"
	"github.com/lauralesteves/copa-guru-backend/internal/models"
	"github.com/lauralesteves/copa-guru-backend/internal/repositories"
	"github.com/lauralesteves/copa-guru-backend/internal/services"
	"github.com/lauralesteves/copa-guru-backend/internal/services/external/leaderboard_trigger"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	awsCfg, err := awsconfig.LoadDefaultConfig(context.Background())
	if err != nil {
		slog.Error("failed to load AWS config", "error", err)
		os.Exit(1)
	}

	db := config.SetupMongo()
	matchRepo := repositories.NewMatchRepository(db)
	predictionRepo := repositories.NewPredictionRepository(db)
	scoringSvc := services.NewScoringService(matchRepo, predictionRepo)
	trigger := leaderboard_trigger.NewLambdaTrigger(awslambda.NewFromConfig(awsCfg), config.GetRebuildLeaderboardFunction())
	svc := services.NewCalculateScoresService(matchRepo, scoringSvc, trigger)

	// Errors are returned so the asynchronous invocation is retried. A retry
	// is safe: points are overwritten, never added.
	lambda.Start(func(ctx context.Context, req models.CalculateScoresRequest) error {
		outcome, err := svc.CalculateScores(ctx, req)
		if outcome != nil {
			slog.Info("calculate_scores finished",
				"matchId", outcome.Match.ID.Hex(),
				"matchNumber", outcome.Match.MatchNumber,
				"total", outcome.Score.Total,
				"exactScores", outcome.Score.ExactScores,
				"correctResults", outcome.Score.CorrectResults)
		}
		if err != nil {
			slog.Error("calculate_scores failed", "matchId", req.MatchID, "matchNumber", req.MatchNumber, "error", err)
		}
		return err
	})
}
