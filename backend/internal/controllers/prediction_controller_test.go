package controllers

import (
	"encoding/json"
	"reflect"
	"sort"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	svcerr "github.com/lauralesteves/copa-guru-backend/internal/middlewares"
	"github.com/lauralesteves/copa-guru-backend/internal/models"
	"github.com/lauralesteves/copa-guru-backend/internal/services"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.uber.org/mock/gomock"
)

func setupPredictionController(t *testing.T) (*services.MockPredictionService, *PredictionController) {
	ctrl := gomock.NewController(t)
	mockSvc := services.NewMockPredictionService(ctrl)
	return mockSvc, NewPredictionController(mockSvc)
}

func matchNumberRequest(value string) events.APIGatewayProxyRequest {
	return events.APIGatewayProxyRequest{PathParameters: map[string]string{"matchNumber": value}}
}

func assertStatus(t *testing.T, resp events.APIGatewayProxyResponse, want int) {
	t.Helper()
	if resp.StatusCode != want {
		t.Fatalf("StatusCode = %d, want %d (body %s)", resp.StatusCode, want, resp.Body)
	}
}

func decodeBody(t *testing.T, resp events.APIGatewayProxyResponse) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal([]byte(resp.Body), &body); err != nil {
		t.Fatalf("unmarshal %q: %v", resp.Body, err)
	}
	return body
}

// --- BatchUpsert ---

func TestBatchUpsert_ReportsSavedAndRejected(t *testing.T) {
	mockSvc, controller := setupPredictionController(t)

	// A missing goal must reach the service as nil, not as zero.
	mockSvc.EXPECT().BatchUpsert("user-42", []models.PredictionInput{
		{MatchNumber: 1, Goals1: goalsPtr(2), Goals2: goalsPtr(0)},
		{MatchNumber: 2, Goals1: goalsPtr(1)},
	}).Return(&models.BatchResult{
		Saved: 1,
		Rejected: []models.RejectedPrediction{
			{Index: 1, MatchNumber: 2, Code: models.GoalsRequired, Reason: "goals are required"},
		},
	}, nil)

	resp, err := controller.BatchUpsert(authedRequest("user-42",
		`{"predictions":[{"matchNumber":1,"goals1":2,"goals2":0},{"matchNumber":2,"goals1":1}]}`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertStatus(t, resp, 200)

	want := map[string]any{
		"saved": 1.0,
		"rejected": []any{map[string]any{
			"index": 1.0, "matchNumber": 2.0, "code": "GOALS_REQUIRED", "reason": "goals are required",
		}},
	}
	if got := decodeBody(t, resp); !reflect.DeepEqual(got, want) {
		t.Errorf("body = %v, want %v", got, want)
	}
}

func TestBatchUpsert_InvalidBody(t *testing.T) {
	for name, body := range map[string]string{
		"empty":               "",
		"malformed":           "{",
		"missing predictions": "{}",
		"null predictions":    `{"predictions":null}`,
		"not a list":          `{"predictions":{}}`,
		"goals not a number":  `{"predictions":[{"matchNumber":1,"goals1":"2","goals2":0}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			_, controller := setupPredictionController(t)
			resp, _ := controller.BatchUpsert(authedRequest("user-42", body))
			assertStatus(t, resp, 400)
		})
	}
}

func TestBatchUpsert_NoAuth(t *testing.T) {
	_, controller := setupPredictionController(t)
	resp, _ := controller.BatchUpsert(events.APIGatewayProxyRequest{Body: `{"predictions":[]}`})
	assertStatus(t, resp, 401)
}

func TestBatchUpsert_ServiceError(t *testing.T) {
	for name, tt := range map[string]struct {
		err  error
		want int
	}{
		"validation": {svcerr.NewValidationError("at most 104 predictions are allowed"), 400},
		"internal":   {svcerr.NewInternalError("failed", nil), 500},
	} {
		t.Run(name, func(t *testing.T) {
			mockSvc, controller := setupPredictionController(t)
			mockSvc.EXPECT().BatchUpsert(gomock.Any(), gomock.Any()).Return(nil, tt.err)
			resp, _ := controller.BatchUpsert(authedRequest("user-42", `{"predictions":[]}`))
			assertStatus(t, resp, tt.want)
		})
	}
}

// --- ListMine ---

func TestListMine_Success(t *testing.T) {
	mockSvc, controller := setupPredictionController(t)

	prediction := func(number int, status models.MatchStatus) *models.PredictionWithMatch {
		return &models.PredictionWithMatch{
			Prediction: models.Prediction{MatchNumber: number, Goals1: 2, Goals2: 1, Points: goalsPtr(10)},
			Match:      &models.Match{MatchNumber: number, Goals1: goalsPtr(2), Goals2: goalsPtr(1), Status: status},
		}
	}
	summary := models.PredictionSummary{Total: 2, ExactScores: 1, TotalPoints: 10}
	mockSvc.EXPECT().ListMyPredictions("user-42", "", "").Return(&models.UserPredictions{
		Predictions: []*models.PredictionWithMatch{
			prediction(1, models.MatchStatusFinished),
			prediction(2, models.MatchStatusLive),
		},
		Summary: summary,
	}, nil)

	resp, err := controller.ListMine(authedRequest("user-42", ""))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertStatus(t, resp, 200)

	var body models.MyPredictionsResponse
	if err := json.Unmarshal([]byte(resp.Body), &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if body.Summary != summary {
		t.Errorf("summary = %+v, want %+v", body.Summary, summary)
	}
	if len(body.Predictions) != 2 {
		t.Fatalf("len(predictions) = %d, want 2", len(body.Predictions))
	}
	finished, live := body.Predictions[0], body.Predictions[1]
	if finished.Points == nil || *finished.Points != 10 || finished.Match.Goals1 == nil {
		t.Errorf("finished match must show points and goals: %+v", finished)
	}
	if live.Points != nil || live.Match.Goals1 != nil || live.Match.Goals2 != nil {
		t.Errorf("unfinished match must hide points and goals: %+v", live)
	}
}

func TestListMine_EmptyIsAList(t *testing.T) {
	mockSvc, controller := setupPredictionController(t)
	mockSvc.EXPECT().ListMyPredictions("user-42", "", "").Return(&models.UserPredictions{}, nil)

	resp, _ := controller.ListMine(authedRequest("user-42", ""))
	assertStatus(t, resp, 200)
	if list, ok := decodeBody(t, resp)["predictions"].([]any); !ok || len(list) != 0 {
		t.Errorf("predictions must be an empty list, body %s", resp.Body)
	}
}

func TestListMine_NormalizesFilters(t *testing.T) {
	mockSvc, controller := setupPredictionController(t)
	mockSvc.EXPECT().ListMyPredictions("user-42", "GROUP_STAGE", "A").Return(&models.UserPredictions{}, nil)

	req := authedRequest("user-42", "")
	req.QueryStringParameters = map[string]string{"stage": "group_stage", "group": " a "}
	resp, _ := controller.ListMine(req)
	assertStatus(t, resp, 200)
}

func TestListMine_InvalidFilter(t *testing.T) {
	for param, value := range map[string]string{"stage": "GROUP", "group": "Z"} {
		t.Run(param, func(t *testing.T) {
			_, controller := setupPredictionController(t)
			req := authedRequest("user-42", "")
			req.QueryStringParameters = map[string]string{param: value}
			resp, _ := controller.ListMine(req)
			assertStatus(t, resp, 400)
		})
	}
}

func TestListMine_NoAuth(t *testing.T) {
	_, controller := setupPredictionController(t)
	resp, _ := controller.ListMine(events.APIGatewayProxyRequest{})
	assertStatus(t, resp, 401)
}

func TestListMine_ServiceError(t *testing.T) {
	mockSvc, controller := setupPredictionController(t)
	mockSvc.EXPECT().ListMyPredictions("user-42", "", "").Return(nil, svcerr.NewInternalError("failed", nil))
	resp, _ := controller.ListMine(authedRequest("user-42", ""))
	assertStatus(t, resp, 500)
}

// --- ListByMatch ---

// The endpoint is public, so the exact set of exposed fields is asserted: a
// new one (email, user ID...) must be a deliberate decision.
func TestListByMatch_ExposesOnlyPublicFields(t *testing.T) {
	mockSvc, controller := setupPredictionController(t)

	mockSvc.EXPECT().ListByMatch(7).Return(&models.MatchPredictions{
		Match: &models.Match{MatchNumber: 7, Status: models.MatchStatusFinished},
		Predictions: []*models.PredictionWithUser{{
			Prediction:  models.Prediction{UserID: bson.NewObjectID(), MatchNumber: 7, Goals1: 3, Goals2: 1, Points: goalsPtr(5)},
			UserName:    "Alice",
			UserPicture: "https://img/alice.png",
		}},
	}, nil)

	resp, err := controller.ListByMatch(matchNumberRequest("7"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertStatus(t, resp, 200)

	body := decodeBody(t, resp)
	if got := body["match"].(map[string]any)["matchNumber"]; got != 7.0 {
		t.Errorf("match.matchNumber = %v, want 7", got)
	}
	entry := body["predictions"].([]any)[0].(map[string]any)
	assertKeys(t, entry, "prediction", "userName", "userPicture")
	if entry["userName"] != "Alice" || entry["userPicture"] != "https://img/alice.png" {
		t.Errorf("unexpected user data: %v", entry)
	}
	prediction := entry["prediction"].(map[string]any)
	assertKeys(t, prediction, "createdAt", "goals1", "goals2", "id", "matchId", "matchNumber", "points", "updatedAt")
	if prediction["goals1"] != 3.0 || prediction["goals2"] != 1.0 || prediction["points"] != 5.0 {
		t.Errorf("unexpected prediction: %v", prediction)
	}
}

func assertKeys(t *testing.T, m map[string]any, want ...string) {
	t.Helper()
	got := make([]string, 0, len(m))
	for k := range m {
		got = append(got, k)
	}
	sort.Strings(got)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("keys = %v, want %v", got, want)
	}
}

func TestListByMatch_InvalidMatchNumber(t *testing.T) {
	for _, value := range []string{"", "abc", "0", "-3"} {
		t.Run(value, func(t *testing.T) {
			_, controller := setupPredictionController(t)
			resp, _ := controller.ListByMatch(matchNumberRequest(value))
			assertStatus(t, resp, 400)
		})
	}
}

func TestListByMatch_ServiceError(t *testing.T) {
	for name, tt := range map[string]struct {
		err  error
		want int
	}{
		"not finished": {svcerr.NewForbiddenError("not finished"), 403},
		"not found":    {svcerr.NewNotFoundError("match not found"), 404},
		"internal":     {svcerr.NewInternalError("failed", nil), 500},
	} {
		t.Run(name, func(t *testing.T) {
			mockSvc, controller := setupPredictionController(t)
			mockSvc.EXPECT().ListByMatch(7).Return(nil, tt.err)
			resp, _ := controller.ListByMatch(matchNumberRequest("7"))
			assertStatus(t, resp, tt.want)
		})
	}
}
