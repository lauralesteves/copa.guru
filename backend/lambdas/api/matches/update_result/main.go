package main

import (
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/lauralesteves/copa-guru-backend/internal/config"
	"github.com/lauralesteves/copa-guru-backend/internal/controllers"
	"github.com/lauralesteves/copa-guru-backend/internal/middlewares"
	"github.com/lauralesteves/copa-guru-backend/internal/repositories"
	"github.com/lauralesteves/copa-guru-backend/internal/services"
)

func main() {
	db := config.SetupMongo()
	matchRepo := repositories.NewMatchRepository(db)
	predictionRepo := repositories.NewPredictionRepository(db)
	leaderboardRepo := repositories.NewLeaderboardRepository(db)

	scoringSvc := services.NewScoringService(matchRepo, predictionRepo)
	leaderboardSvc := services.NewLeaderboardService(leaderboardRepo, predictionRepo)
	matchResultSvc := services.NewMatchResultService(matchRepo, scoringSvc, leaderboardSvc)

	ctrl := controllers.NewAdminMatchController(matchResultSvc)
	lambda.Start(middlewares.WithCors(ctrl.UpdateMatchResult))
}
