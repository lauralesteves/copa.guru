package controllers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/lauralesteves/copa-guru-backend/internal/middlewares"
	"github.com/lauralesteves/copa-guru-backend/internal/models"
	"github.com/lauralesteves/copa-guru-backend/internal/services"
)

type PredictionController struct {
	predictionService services.PredictionService
}

func NewPredictionController(predictionService services.PredictionService) *PredictionController {
	return &PredictionController{predictionService: predictionService}
}

// BatchUpsert handles PUT /predictions/batch requests.
// Creates or updates the authenticated user's predictions. Items are accepted
// or rejected one by one, so the response is 200 even if all are rejected.
//
// Body: { predictions: [{ matchNumber: int, goals1: int, goals2: int }] }
//   - predictions: required, at most 104 items
//   - goals1, goals2: 0 to 99
//
// Responses:
//   - 200: { saved: int, rejected: [{ index, matchNumber, code, reason }] }
//   - 400: Invalid body or too many predictions
//   - 401: Missing or invalid authorization
//   - 500: Internal server error
//
// Authentication: Bearer token
func (c *PredictionController) BatchUpsert(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	userID := middlewares.GetId(request)
	if userID == "" {
		return middlewares.UnauthorizedResponse(), nil
	}

	dto, errResp := parseAndValidate[models.BatchUpsertRequestDTO](request)
	if dto == nil {
		return errResp, nil
	}

	result, err := c.predictionService.BatchUpsert(userID, dto.Predictions)
	if err != nil {
		return middlewares.HandleServiceError(err), nil
	}

	return middlewares.SuccessResponse(result, http.StatusOK), nil
}

// ListMine handles GET /predictions/me requests.
// Returns the authenticated user's predictions ordered by match number, with
// a summary of the listed ones. Points and match goals are null until the
// match is FINISHED.
//
// Query Parameters (case insensitive):
//   - stage: GROUP_STAGE, ROUND_OF_32, ROUND_OF_16, QUARTER_FINALS, SEMI_FINALS, THIRD_PLACE or FINAL
//   - group: A to L
//
// Responses:
//   - 200: MyPredictionsResponse
//   - 400: Invalid filter
//   - 401: Missing or invalid authorization
//   - 500: Internal server error
//
// Authentication: Bearer token
func (c *PredictionController) ListMine(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	userID := middlewares.GetId(request)
	if userID == "" {
		return middlewares.UnauthorizedResponse(), nil
	}

	stage := strings.ToUpper(strings.TrimSpace(middlewares.GetQueryString(request, "stage")))
	if stage != "" && !models.IsValidStage(stage) {
		return middlewares.BadRequestResponse([]string{"invalid stage"}), nil
	}
	group := strings.ToUpper(strings.TrimSpace(middlewares.GetQueryString(request, "group")))
	if group != "" && !models.IsValidGroup(group) {
		return middlewares.BadRequestResponse([]string{"invalid group"}), nil
	}

	predictions, err := c.predictionService.ListMyPredictions(userID, stage, group)
	if err != nil {
		return middlewares.HandleServiceError(err), nil
	}

	return middlewares.SuccessResponse(predictions.ToDTO(), http.StatusOK), nil
}

// ListByMatch handles GET /predictions/match/{matchNumber} requests.
// Returns everyone's predictions for a FINISHED match. Users are identified
// by name and picture only.
//
// Path Parameters:
//   - matchNumber: the match number (1 to 104)
//
// Responses:
//   - 200: MatchPredictionsResponse
//   - 400: Invalid match number
//   - 403: Match has not finished
//   - 404: Match not found
//   - 500: Internal server error
//
// Authentication: None
func (c *PredictionController) ListByMatch(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	matchNumber, err := strconv.Atoi(request.PathParameters["matchNumber"])
	if err != nil || matchNumber <= 0 {
		return middlewares.BadRequestResponse([]string{"invalid matchNumber"}), nil
	}

	predictions, err := c.predictionService.ListByMatch(matchNumber)
	if err != nil {
		return middlewares.HandleServiceError(err), nil
	}

	return middlewares.SuccessResponse(predictions.ToDTO(), http.StatusOK), nil
}
