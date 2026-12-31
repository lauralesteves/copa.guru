package controllers

import (
	"net/http"
	"strconv"

	"github.com/aws/aws-lambda-go/events"
	"github.com/lauralesteves/copa-guru-backend/internal/middlewares"
	"github.com/lauralesteves/copa-guru-backend/internal/models"
	"github.com/lauralesteves/copa-guru-backend/internal/services"
)

type MatchController struct {
	matchService services.MatchService
}

func NewMatchController(matchService services.MatchService) *MatchController {
	return &MatchController{matchService: matchService}
}

// ListMatches handles GET /matches requests.
// Returns every match ordered by match number.
//
// Query Parameters:
//   - stage: GROUP_STAGE, ROUND_OF_32, ROUND_OF_16, QUARTER_FINALS, SEMI_FINALS, THIRD_PLACE or FINAL
//   - group: A to L
//   - status: SCHEDULED, LIVE, FINISHED, POSTPONED or CANCELLED
//
// Responses:
//   - 200: { matches: MatchDTO[], total: int }
//   - 400: Invalid filter
//   - 500: Internal server error
//
// Authentication: None
func (c *MatchController) ListMatches(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	filters := models.MatchFilters{
		Stage:  middlewares.GetQueryString(request, "stage"),
		Group:  middlewares.GetQueryString(request, "group"),
		Status: models.MatchStatus(middlewares.GetQueryString(request, "status")),
	}

	matches, err := c.matchService.ListMatches(filters)
	if err != nil {
		return middlewares.HandleServiceError(err), nil
	}

	dtos := make([]*models.MatchDTO, len(matches))
	for i, m := range matches {
		dtos[i] = m.ToDTO()
	}

	return middlewares.SuccessResponse(map[string]interface{}{
		"matches": dtos,
		"total":   len(dtos),
	}, http.StatusOK), nil
}

// GetMatch handles GET /matches/{matchNumber} requests.
// Returns a match with its prediction count and, once FINISHED, the
// distribution of predicted outcomes.
//
// Path Parameters:
//   - matchNumber: the match number (1 to 104)
//
// Responses:
//   - 200: MatchDetailDTO
//   - 400: Invalid match number
//   - 404: Match not found
//   - 500: Internal server error
//
// Authentication: None
func (c *MatchController) GetMatch(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	matchNumber, err := strconv.Atoi(request.PathParameters["matchNumber"])
	if err != nil || matchNumber <= 0 {
		return middlewares.BadRequestResponse([]string{"invalid matchNumber"}), nil
	}

	detail, err := c.matchService.GetMatch(matchNumber)
	if err != nil {
		return middlewares.HandleServiceError(err), nil
	}

	return middlewares.SuccessResponse(detail.ToDTO(), http.StatusOK), nil
}
