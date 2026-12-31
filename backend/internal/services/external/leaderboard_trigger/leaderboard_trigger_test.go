package leaderboard_trigger

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/lambda"
	"github.com/aws/aws-sdk-go-v2/service/lambda/types"
	"go.uber.org/mock/gomock"
)

func TestLambdaTrigger_InvokesAsync(t *testing.T) {
	ctrl := gomock.NewController(t)
	invoker := NewMockLambdaInvoker(ctrl)

	invoker.EXPECT().Invoke(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, in *lambda.InvokeInput, _ ...func(*lambda.Options)) (*lambda.InvokeOutput, error) {
			if got := aws.ToString(in.FunctionName); got != "copa-guru-rebuild-leaderboard" {
				t.Errorf("FunctionName = %q, want copa-guru-rebuild-leaderboard", got)
			}
			if in.InvocationType != types.InvocationTypeEvent {
				t.Errorf("InvocationType = %q, want Event", in.InvocationType)
			}
			var p Payload
			if err := json.Unmarshal(in.Payload, &p); err != nil {
				t.Fatalf("invalid payload: %v", err)
			}
			if p.MatchID != "abc123" {
				t.Errorf("MatchID = %q, want abc123", p.MatchID)
			}
			return &lambda.InvokeOutput{StatusCode: 202}, nil
		})

	trigger := NewLambdaTrigger(invoker, "copa-guru-rebuild-leaderboard")
	if err := trigger.Trigger(context.Background(), "abc123"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestLambdaTrigger_InvokeError(t *testing.T) {
	ctrl := gomock.NewController(t)
	invoker := NewMockLambdaInvoker(ctrl)
	invoker.EXPECT().Invoke(gomock.Any(), gomock.Any()).Return(nil, errors.New("access denied"))

	trigger := NewLambdaTrigger(invoker, "copa-guru-rebuild-leaderboard")
	if err := trigger.Trigger(context.Background(), "abc123"); err == nil {
		t.Fatal("expected error")
	}
}

func TestLambdaTrigger_FunctionError(t *testing.T) {
	ctrl := gomock.NewController(t)
	invoker := NewMockLambdaInvoker(ctrl)
	invoker.EXPECT().Invoke(gomock.Any(), gomock.Any()).
		Return(&lambda.InvokeOutput{FunctionError: aws.String("Unhandled")}, nil)

	trigger := NewLambdaTrigger(invoker, "copa-guru-rebuild-leaderboard")
	if err := trigger.Trigger(context.Background(), "abc123"); err == nil {
		t.Fatal("expected error")
	}
}

func TestLambdaTrigger_NoFunctionSkips(t *testing.T) {
	ctrl := gomock.NewController(t)
	invoker := NewMockLambdaInvoker(ctrl) // no calls expected

	trigger := NewLambdaTrigger(invoker, "")
	if err := trigger.Trigger(context.Background(), "abc123"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
