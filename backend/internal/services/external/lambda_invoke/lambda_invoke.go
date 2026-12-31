//go:generate mockgen -source=lambda_invoke.go -destination=lambda_invoke_mock.go -package=lambda_invoke

// Package lambda_invoke holds the asynchronous Lambda invocation shared by the
// worker triggers (scores_trigger, leaderboard_trigger).
package lambda_invoke

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/lambda"
	"github.com/aws/aws-sdk-go-v2/service/lambda/types"
)

// Invoker is the subset of the AWS Lambda client used to start a worker.
type Invoker interface {
	Invoke(ctx context.Context, params *lambda.InvokeInput, optFns ...func(*lambda.Options)) (*lambda.InvokeOutput, error)
}

// InvokeAsync invokes functionName with InvocationType Event and payload
// encoded as JSON. It only waits for Lambda to queue the event, not for the
// function to run.
func InvokeAsync(ctx context.Context, invoker Invoker, functionName string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	out, err := invoker.Invoke(ctx, &lambda.InvokeInput{
		FunctionName:   aws.String(functionName),
		InvocationType: types.InvocationTypeEvent,
		Payload:        body,
	})
	if err != nil {
		return fmt.Errorf("invoke %s: %w", functionName, err)
	}
	if out.FunctionError != nil {
		return fmt.Errorf("invoke %s: %s", functionName, aws.ToString(out.FunctionError))
	}
	return nil
}
