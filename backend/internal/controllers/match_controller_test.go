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

func setupMatchController(t *testing.T) (*gomock.Controller, *services.MockMatchService, *MatchController) {
	ctrl := gomock.NewController(t)
	mockSvc := services.NewMockMatchService(ctrl)
	controller := NewMatchController(mockSvc)
	return ctrl, mockSvc, controller
}

// --- ListMatches ---

func TestListMatches_Success(t *testing.T) {
	ctrl, mockSvc, controller := setupMatchController(t)
	defer ctrl.Finish()

	mockSvc.EXPECT().ListMatches(models.MatchFilters{}).Return([]*models.Match{
		{ID: bson.NewObjectID(), MatchNumber: 1},
		{ID: bson.NewObjectID(), MatchNumber: 2},
	}, nil)

	resp, err := controller.ListMatches(events.APIGatewayProxyRequest{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("StatusCode = %d, want 200", resp.StatusCode)
	}

	var body map[string]interface{}
	json.Unmarshal([]byte(resp.Body), &body)
	matches := body["matches"].([]interface{})
	if len(matches) != 2 {
		t.Errorf("len(matches) = %d, want 2", len(matches))
	}
	if body["total"].(float64) != 2 {
		t.Errorf("total = %v, want 2", body["total"])
	}
}

func TestListMatches_PassesFilters(t *testing.T) {
	ctrl, mockSvc, controller := setupMatchController(t)
	defer ctrl.Finish()

	mockSvc.EXPECT().ListMatches(models.MatchFilters{
		Stage:  "GROUP_STAGE",
		Group:  "A",
		Status: models.MatchStatusFinished,
	}).Return([]*models.Match{}, nil)

	req := events.APIGatewayProxyRequest{
		QueryStringParameters: map[string]string{"stage": "GROUP_STAGE", "group": "A", "status": "FINISHED"},
	}
	resp, _ := controller.ListMatches(req)
	if resp.StatusCode != 200 {
		t.Errorf("StatusCode = %d, want 200", resp.StatusCode)
	}

	var body map[string]interface{}
	json.Unmarshal([]byte(resp.Body), &body)
	if matches, ok := body["matches"].([]interface{}); !ok || len(matches) != 0 {
		t.Errorf("matches = %v, want empty list", body["matches"])
	}
}

func TestListMatches_ServiceError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"validation", svcerr.NewValidationError("invalid stage"), 400},
		{"internal", svcerr.NewInternalError("failed", nil), 500},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl, mockSvc, controller := setupMatchController(t)
			defer ctrl.Finish()

			mockSvc.EXPECT().ListMatches(gomock.Any()).Return(nil, tt.err)

			resp, _ := controller.ListMatches(events.APIGatewayProxyRequest{})
			if resp.StatusCode != tt.want {
				t.Errorf("StatusCode = %d, want %d", resp.StatusCode, tt.want)
			}
		})
	}
}

// --- GetMatch ---

func TestGetMatch_Success(t *testing.T) {
	ctrl, mockSvc, controller := setupMatchController(t)
	defer ctrl.Finish()

	match := &models.Match{ID: bson.NewObjectID(), MatchNumber: 7, Status: models.MatchStatusFinished}
	mockSvc.EXPECT().GetMatch(7).Return(&models.MatchDetail{
		Match:           match,
		PredictionCount: 4,
		Distribution:    &models.PredictionDistribution{Total: 4, HomeWin: 2, Draw: 1, AwayWin: 1},
	}, nil)

	req := events.APIGatewayProxyRequest{PathParameters: map[string]string{"matchNumber": "7"}}
	resp, err := controller.GetMatch(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("StatusCode = %d, want 200", resp.StatusCode)
	}

	var body models.MatchDetailDTO
	if err := json.Unmarshal([]byte(resp.Body), &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if body.MatchNumber != 7 || body.ID != match.ID.Hex() {
		t.Errorf("match = %+v", body.MatchDTO)
	}
	if body.PredictionCount != 4 {
		t.Errorf("predictionCount = %d, want 4", body.PredictionCount)
	}
	want := models.PredictionDistributionDTO{HomeWin: 2, Draw: 1, AwayWin: 1}
	if body.Distribution == nil || *body.Distribution != want {
		t.Errorf("distribution = %+v, want %+v", body.Distribution, want)
	}
}

func TestGetMatch_InvalidMatchNumber(t *testing.T) {
	for _, value := range []string{"", "abc", "0", "-3"} {
		t.Run(value, func(t *testing.T) {
			ctrl, _, controller := setupMatchController(t)
			defer ctrl.Finish()

			req := events.APIGatewayProxyRequest{PathParameters: map[string]string{"matchNumber": value}}
			resp, _ := controller.GetMatch(req)
			if resp.StatusCode != 400 {
				t.Errorf("StatusCode = %d, want 400", resp.StatusCode)
			}
		})
	}
}

func TestGetMatch_NotFound(t *testing.T) {
	ctrl, mockSvc, controller := setupMatchController(t)
	defer ctrl.Finish()

	mockSvc.EXPECT().GetMatch(999).Return(nil, svcerr.NewNotFoundError("match not found"))

	req := events.APIGatewayProxyRequest{PathParameters: map[string]string{"matchNumber": "999"}}
	resp, _ := controller.GetMatch(req)
	if resp.StatusCode != 404 {
		t.Errorf("StatusCode = %d, want 404", resp.StatusCode)
	}
}
