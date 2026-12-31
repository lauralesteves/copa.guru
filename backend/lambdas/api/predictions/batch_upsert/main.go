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
	predictionSvc := services.NewPredictionService(matchRepo, predictionRepo)

	ctrl := controllers.NewPredictionController(predictionSvc)
	lambda.Start(middlewares.WithCors(ctrl.BatchUpsert))
}
