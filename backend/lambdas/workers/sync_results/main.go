package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	awslambda "github.com/aws/aws-sdk-go-v2/service/lambda"
	"github.com/lauralesteves/copa-guru-backend/internal/config"
	"github.com/lauralesteves/copa-guru-backend/internal/repositories"
	"github.com/lauralesteves/copa-guru-backend/internal/services"
	"github.com/lauralesteves/copa-guru-backend/internal/services/external/football_data"
	"github.com/lauralesteves/copa-guru-backend/internal/services/external/scores_trigger"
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
	client := football_data.NewClient(config.GetFootballDataAPIKey())
	trigger := scores_trigger.NewLambdaTrigger(awslambda.NewFromConfig(awsCfg), config.GetCalculateScoresFunction())
	svc := services.NewSyncResultsService(matchRepo, client, trigger, nil)

	lambda.Start(func(ctx context.Context) error {
		summary, err := svc.SyncResults(ctx)
		if summary != nil {
			if summary.Skipped {
				slog.Info("sync_results skipped: no match scheduled today or live")
			} else {
				slog.Info("sync_results finished",
					"fetched", summary.Fetched,
					"updated", summary.Updated,
					"finished", summary.Finished,
					"scoringTriggered", summary.ScoringTriggered,
					"scoringFailed", summary.ScoringFailed,
					"notFound", summary.NotFound,
					"invalid", summary.Invalid)
			}
		}
		if err != nil {
			slog.Error("sync_results failed", "error", err)
		}
		return err
	})
}
