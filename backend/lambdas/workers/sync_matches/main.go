// Command sync_matches is the scheduled worker that imports the World Cup
// schedule from football-data.org into MongoDB (see MatchSyncService).
package main

import (
	"context"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/lauralesteves/copa-guru-backend/internal/config"
	"github.com/lauralesteves/copa-guru-backend/internal/models"
	"github.com/lauralesteves/copa-guru-backend/internal/repositories"
	"github.com/lauralesteves/copa-guru-backend/internal/services"
	"github.com/lauralesteves/copa-guru-backend/internal/services/external/football_data"
)

func main() {
	db := config.SetupMongo()
	matchRepo := repositories.NewMatchRepository(db)
	client := football_data.NewClient(config.GetFootballDataAPIKey())
	syncSvc := services.NewMatchSyncService(client, matchRepo)

	lambda.Start(func(ctx context.Context) (*models.MatchSyncResult, error) {
		return syncSvc.SyncMatches(ctx)
	})
}
