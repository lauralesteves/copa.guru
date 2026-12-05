package main

import (
	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/lauralesteves/copa-guru-backend/internal/middlewares"
)

func handler(events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	return middlewares.SuccessResponse(map[string]string{"status": "ok"}, 200), nil
}

func main() {
	lambda.Start(middlewares.WithCors(handler))
}
