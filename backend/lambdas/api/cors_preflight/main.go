// Command cors_preflight answers the OPTIONS preflight of every API route,
// echoing Access-Control-Allow-Origin only for origins in CORS_ALLOWED_ORIGINS.
package main

import (
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/lauralesteves/copa-guru-backend/internal/config"
	"github.com/lauralesteves/copa-guru-backend/internal/middlewares"
)

func main() {
	lambda.Start(middlewares.PreflightHandler(config.GetCorsAllowedOrigins()))
}
