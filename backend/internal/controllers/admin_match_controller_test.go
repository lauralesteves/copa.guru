package controllers

import (
	"encoding/json"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	svcerr "github.com/lauralesteves/copa-guru-backend/internal/middlewares"
	"github.com/lauralesteves/copa-guru-backend/internal/models"
	"github.com/lauralesteves/copa-guru-backend/internal/services"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.uber.org/mock/gomock"
)

func setupAdminMatchController(t *testing.T) (*services.MockMatchResultService, *AdminMatchController) {
	ctrl := gomock.NewController(t)
	mockSvc := services.NewMockMatchResultService(ctrl)
	return mockSvc, NewAdminMatchController(mockSvc)
}

func updateResultRequest(matchNumber, body string, query map[string]string) events.APIGatewayProxyRequest {
	return events.APIGatewayProxyRequest{
		PathParameters:        map[string]string{"matchNumber": matchNumber},
		QueryStringParameters: query,
		Body:                  body,
	}
}

func goalsPtr(v int) *int { return &v }

func TestUpdateMatchResult_Success(t *testing.T) {
	mockSvc, controller := setupAdminMatchController(t)

	match := &models.Match{
		ID: bson.NewObjectID(), MatchNumber: 1,
		Goals1: goalsPtr(2), Goals2: goalsPtr(1), Status: models.MatchStatusFinished,
	}
	mockSvc.EXPECT().UpdateResult(1, models.MatchResultUpdate{
		Goals1: goalsPtr(2), Goals2: goalsPtr(1), Status: models.MatchStatusFinished,
	}).Return(&models.MatchResultOutcome{Match: match}, nil)

	resp, err := controller.UpdateMatchResult(updateResultRequest("1", `{"goals1":2,"goals2":1,"status":"FINISHED"}`, nil))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("StatusCode = %d, want 200 (body %s)", resp.StatusCode, resp.Body)
	}

	var body map[string]interface{}
	json.Unmarshal([]byte(resp.Body), &body)
	got := body["match"].(map[string]interface{})
	if got["goals1"].(float64) != 2 || got["goals2"].(float64) != 1 || got["status"] != "FINISHED" {
		t.Errorf("match = %v, want 2-1 FINISHED", got)
	}
	if _, ok := body["recalculation"]; ok {
		t.Errorf("recalculation present without recalculate flag")
	}
}

func TestUpdateMatchResult_Recalculate(t *testing.T) {
	mockSvc, controller := setupAdminMatchController(t)

	mockSvc.EXPECT().UpdateResult(3, models.MatchResultUpdate{
		Goals1: goalsPtr(0), Goals2: goalsPtr(0), Status: models.MatchStatusFinished, Recalculate: true,
	}).Return(&models.MatchResultOutcome{
		Match: &models.Match{ID: bson.NewObjectID(), MatchNumber: 3},
		Score: &models.ScoreResult{Total: 4, ExactScores: 1, CorrectResults: 2},
	}, nil)

	resp, _ := controller.UpdateMatchResult(updateResultRequest("3",
		`{"goals1":0,"goals2":0,"status":"FINISHED"}`, map[string]string{"recalculate": "true"}))
	if resp.StatusCode != 200 {
		t.Fatalf("StatusCode = %d, want 200 (body %s)", resp.StatusCode, resp.Body)
	}

	var body map[string]interface{}
	json.Unmarshal([]byte(resp.Body), &body)
	recalc, ok := body["recalculation"].(map[string]interface{})
	if !ok {
		t.Fatalf("recalculation missing in %s", resp.Body)
	}
	if recalc["total"].(float64) != 4 || recalc["exactScores"].(float64) != 1 || recalc["correctResults"].(float64) != 2 {
		t.Errorf("recalculation = %v, want 4/1/2", recalc)
	}
}

func TestUpdateMatchResult_StatusWithoutGoals(t *testing.T) {
	mockSvc, controller := setupAdminMatchController(t)

	mockSvc.EXPECT().UpdateResult(10, models.MatchResultUpdate{Status: models.MatchStatusPostponed}).
		Return(&models.MatchResultOutcome{Match: &models.Match{ID: bson.NewObjectID(), MatchNumber: 10}}, nil)

	resp, _ := controller.UpdateMatchResult(updateResultRequest("10", `{"status":"POSTPONED"}`, nil))
	if resp.StatusCode != 200 {
		t.Errorf("StatusCode = %d, want 200 (body %s)", resp.StatusCode, resp.Body)
	}
}

func TestUpdateMatchResult_BadRequests(t *testing.T) {
	tests := []struct {
		name        string
		matchNumber string
		body        string
		query       map[string]string
	}{
		{"non numeric match number", "abc", `{"goals1":1,"goals2":0,"status":"FINISHED"}`, nil},
		{"zero match number", "0", `{"goals1":1,"goals2":0,"status":"FINISHED"}`, nil},
		{"invalid recalculate", "1", `{"goals1":1,"goals2":0,"status":"FINISHED"}`, map[string]string{"recalculate": "maybe"}},
		{"empty body", "1", ``, nil},
		{"malformed body", "1", `{"goals1":`, nil},
		{"missing status", "1", `{"goals1":1,"goals2":0}`, nil},
		{"negative goals", "1", `{"goals1":-1,"goals2":0,"status":"FINISHED"}`, nil},
		{"too many goals", "1", `{"goals1":1,"goals2":100,"status":"FINISHED"}`, nil},
		{"non integer goals", "1", `{"goals1":1.5,"goals2":0,"status":"FINISHED"}`, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, controller := setupAdminMatchController(t)

			resp, err := controller.UpdateMatchResult(updateResultRequest(tt.matchNumber, tt.body, tt.query))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if resp.StatusCode != 400 {
				t.Errorf("StatusCode = %d, want 400", resp.StatusCode)
			}
		})
	}
}

func TestUpdateMatchResult_ServiceErrors(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{"validation", svcerr.NewValidationError("goals1 and goals2 are required for status FINISHED"), 400},
		{"not found", svcerr.NewNotFoundError("match not found"), 404},
		{"internal", svcerr.NewInternalError("failed to update match result", nil), 500},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc, controller := setupAdminMatchController(t)
			mockSvc.EXPECT().UpdateResult(gomock.Any(), gomock.Any()).Return(nil, tt.err)

			resp, _ := controller.UpdateMatchResult(updateResultRequest("1", `{"status":"FINISHED"}`, nil))
			if resp.StatusCode != tt.wantStatus {
				t.Errorf("StatusCode = %d, want %d", resp.StatusCode, tt.wantStatus)
			}
		})
	}
}
