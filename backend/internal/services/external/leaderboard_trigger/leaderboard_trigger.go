//go:generate mockgen -source=leaderboard_trigger.go -destination=leaderboard_trigger_mock.go -package=leaderboard_trigger

// Package leaderboard_trigger starts the rebuild of the leaderboard, which
// runs in the rebuild_leaderboard worker Lambda.
package leaderboard_trigger

import (
	"context"
	"log/slog"

	"github.com/aws/aws-sdk-go-v2/service/lambda"
	"github.com/lauralesteves/copa-guru-backend/internal/services/external/lambda_invoke"
)

// LeaderboardTrigger asks for the leaderboard to be rebuilt after the points
// of a match changed.
type LeaderboardTrigger interface {
	Trigger(ctx context.Context, matchID string) error
}

// LambdaInvoker is the subset of the AWS Lambda client used by the trigger.
type LambdaInvoker interface {
	Invoke(ctx context.Context, params *lambda.InvokeInput, optFns ...func(*lambda.Options)) (*lambda.InvokeOutput, error)
}

// Payload is the event sent to the rebuild_leaderboard Lambda. The rebuild
// covers every scored prediction; MatchID only tells which match caused it.
type Payload struct {
	MatchID string `json:"matchId,omitempty"`
}

type lambdaTrigger struct {
	invoker      LambdaInvoker
	functionName string
}

// NewLambdaTrigger invokes functionName asynchronously (InvocationType
// Event) with a Payload. When functionName is empty the returned trigger only
// logs and skips, so the worker still runs where rebuild_leaderboard is not
// deployed (e.g. locally).
func NewLambdaTrigger(invoker LambdaInvoker, functionName string) LeaderboardTrigger {
	if functionName == "" {
		return noopTrigger{}
	}
	return &lambdaTrigger{invoker: invoker, functionName: functionName}
}

func (t *lambdaTrigger) Trigger(ctx context.Context, matchID string) error {
	return lambda_invoke.InvokeAsync(ctx, t.invoker, t.functionName, Payload{MatchID: matchID})
}

type noopTrigger struct{}

func (noopTrigger) Trigger(_ context.Context, matchID string) error {
	slog.Warn("rebuild_leaderboard function not configured, skipping leaderboard rebuild", "matchId", matchID)
	return nil
}
