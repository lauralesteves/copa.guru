package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"testing"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/lauralesteves/copa-guru-backend/internal/services"
	"github.com/lauralesteves/copa-guru-backend/internal/services/external/leaderboard_trigger"
	"go.uber.org/mock/gomock"
)

const matchID = "665f1c2ab3e4d5f6a7b8c9d0"

// captureLogs redirects the default logger to a buffer during the test.
func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return &buf
}

func TestHandler_AcceptsEveryTrigger(t *testing.T) {
	fromCalculateScores, err := json.Marshal(leaderboard_trigger.Payload{MatchID: matchID})
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name        string
		payload     string
		wantMatchID string
		wantSource  string
	}{
		{"calculate_scores", string(fromCalculateScores), matchID, ""},
		{"schedule", `{"version":"0","id":"53dc4d37-cffa-4f76-80c9-8b7d4a4d2eaa","detail-type":"Scheduled Event","source":"aws.events",` +
			`"account":"123456789012","time":"2026-06-12T04:00:00Z","region":"us-east-1",` +
			`"resources":["arn:aws:events:us-east-1:123456789012:rule/copa-guru-rebuild-leaderboard-daily"],"detail":{}}`, "", "aws.events"},
		{"manual", `{}`, "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logs := captureLogs(t)
			svc := services.NewMockLeaderboardService(gomock.NewController(t))
			svc.EXPECT().RebuildLeaderboard().Return(nil)

			// Goes through the Lambda runtime decoding, as in production.
			if _, err := lambda.NewHandler(newHandler(svc)).Invoke(context.Background(), []byte(tt.payload)); err != nil {
				t.Fatalf("Invoke() error: %v", err)
			}

			var entry struct{ MatchID, Source string }
			if err := json.NewDecoder(logs).Decode(&entry); err != nil {
				t.Fatalf("decode log: %v", err)
			}
			if entry.MatchID != tt.wantMatchID || entry.Source != tt.wantSource {
				t.Errorf("logged matchId %q source %q, want %q and %q", entry.MatchID, entry.Source, tt.wantMatchID, tt.wantSource)
			}
		})
	}
}

func TestHandler_ReturnsErrorSoLambdaRetries(t *testing.T) {
	captureLogs(t)
	want := errors.New("db error")
	svc := services.NewMockLeaderboardService(gomock.NewController(t))
	svc.EXPECT().RebuildLeaderboard().Return(want)

	if err := newHandler(svc)(context.Background(), event{}); !errors.Is(err, want) {
		t.Errorf("error = %v, want %v", err, want)
	}
}
