//go:generate mockgen -source=scores_trigger.go -destination=scores_trigger_mock.go -package=scores_trigger

// Package scores_trigger starts the calculation of prediction points of a
// finished match, which runs in the calculate_scores worker Lambda.
package scores_trigger

import (
	"context"
	"log/slog"

	"github.com/aws/aws-sdk-go-v2/service/lambda"
	"github.com/lauralesteves/copa-guru-backend/internal/services/external/lambda_invoke"
)

// ScoresTrigger asks for the points of a finished match to be calculated.
type ScoresTrigger interface {
	Trigger(ctx context.Context, matchID string) error
}

// LambdaInvoker is the subset of the AWS Lambda client used by the trigger.
type LambdaInvoker interface {
	Invoke(ctx context.Context, params *lambda.InvokeInput, optFns ...func(*lambda.Options)) (*lambda.InvokeOutput, error)
}

// Payload is the event sent to the calculate_scores Lambda.
type Payload struct {
	MatchID string `json:"matchId"`
}

type lambdaTrigger struct {
	invoker      LambdaInvoker
	functionName string
}

// NewLambdaTrigger invokes functionName asynchronously (InvocationType
// Event) with a Payload. When functionName is empty the returned trigger only
// logs and skips, so the worker still runs where calculate_scores is not
// deployed (e.g. locally).
func NewLambdaTrigger(invoker LambdaInvoker, functionName string) ScoresTrigger {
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
	slog.Warn("calculate_scores function not configured, skipping score calculation", "matchId", matchID)
	return nil
}
