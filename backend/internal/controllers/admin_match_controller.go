package controllers

import (
	"net/http"
	"strconv"

	"github.com/aws/aws-lambda-go/events"
	"github.com/lauralesteves/copa-guru-backend/internal/middlewares"
	"github.com/lauralesteves/copa-guru-backend/internal/models"
	"github.com/lauralesteves/copa-guru-backend/internal/services"
)

type AdminMatchController struct {
	matchResultService services.MatchResultService
}

func NewAdminMatchController(matchResultService services.MatchResultService) *AdminMatchController {
	return &AdminMatchController{matchResultService: matchResultService}
}

// UpdateMatchResult handles PUT /admin/matches/{matchNumber}/result requests.
// Sets the score and status of a match by hand, the fallback for when the
// football-data.org sync fails.
//
// Path Parameters:
//   - matchNumber: the match number (1 to 104)
//
// Query Parameters:
//   - recalculate: true to score the predictions and rebuild the leaderboard
//     after the update (status must be FINISHED). Defaults to false.
//
// Body: { goals1: int, goals2: int, status: string }
//   - goals1, goals2: 0 to 99, required for LIVE and FINISHED, omitted otherwise
//   - status: SCHEDULED, LIVE, FINISHED, POSTPONED or CANCELLED
//
// Responses:
//   - 200: { match: MatchDTO, recalculation?: RecalculationDTO }
//   - 400: Invalid match number, body or recalculate flag
//   - 404: Match not found
//   - 500: Internal server error
//
// Authentication: Basic (admin)
func (c *AdminMatchController) UpdateMatchResult(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	matchNumber, err := strconv.Atoi(request.PathParameters["matchNumber"])
	if err != nil || matchNumber <= 0 {
		return middlewares.BadRequestResponse([]string{"invalid matchNumber"}), nil
	}

	recalculate := false
	if value := middlewares.GetQueryString(request, "recalculate"); value != "" {
		recalculate, err = strconv.ParseBool(value)
		if err != nil {
			return middlewares.BadRequestResponse([]string{"invalid recalculate, must be true or false"}), nil
		}
	}

	dto, errResp := parseAndValidate[models.UpdateMatchResultDTO](request)
	if dto == nil {
		return errResp, nil
	}

	outcome, err := c.matchResultService.UpdateResult(matchNumber, models.MatchResultUpdate{
		Goals1:      dto.Goals1,
		Goals2:      dto.Goals2,
		Status:      models.MatchStatus(dto.Status),
		Recalculate: recalculate,
	})
	if err != nil {
		return middlewares.HandleServiceError(err), nil
	}

	return middlewares.SuccessResponse(outcome.ToDTO(), http.StatusOK), nil
}
