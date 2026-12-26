package lambda_invoke

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/lambda"
	"github.com/aws/aws-sdk-go-v2/service/lambda/types"
	"go.uber.org/mock/gomock"
)

func TestInvokeAsync_SendsEvent(t *testing.T) {
	ctrl := gomock.NewController(t)
	invoker := NewMockInvoker(ctrl)

	invoker.EXPECT().Invoke(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, in *lambda.InvokeInput, _ ...func(*lambda.Options)) (*lambda.InvokeOutput, error) {
			if got := aws.ToString(in.FunctionName); got != "copa-guru-worker" {
				t.Errorf("FunctionName = %q, want copa-guru-worker", got)
			}
			if in.InvocationType != types.InvocationTypeEvent {
				t.Errorf("InvocationType = %q, want Event", in.InvocationType)
			}
			if got := string(in.Payload); got != `{"id":"abc"}` {
				t.Errorf("Payload = %s, want {\"id\":\"abc\"}", got)
			}
			return &lambda.InvokeOutput{StatusCode: 202}, nil
		})

	payload := struct {
		ID string `json:"id"`
	}{ID: "abc"}
	if err := InvokeAsync(context.Background(), invoker, "copa-guru-worker", payload); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestInvokeAsync_InvokeError(t *testing.T) {
	ctrl := gomock.NewController(t)
	invoker := NewMockInvoker(ctrl)
	invoker.EXPECT().Invoke(gomock.Any(), gomock.Any()).Return(nil, errors.New("access denied"))

	if err := InvokeAsync(context.Background(), invoker, "copa-guru-worker", nil); err == nil {
		t.Fatal("expected error")
	}
}

func TestInvokeAsync_FunctionError(t *testing.T) {
	ctrl := gomock.NewController(t)
	invoker := NewMockInvoker(ctrl)
	invoker.EXPECT().Invoke(gomock.Any(), gomock.Any()).
		Return(&lambda.InvokeOutput{FunctionError: aws.String("Unhandled")}, nil)

	if err := InvokeAsync(context.Background(), invoker, "copa-guru-worker", nil); err == nil {
		t.Fatal("expected error")
	}
}

func TestInvokeAsync_InvalidPayload(t *testing.T) {
	ctrl := gomock.NewController(t)
	invoker := NewMockInvoker(ctrl) // no calls expected

	if err := InvokeAsync(context.Background(), invoker, "copa-guru-worker", make(chan int)); err == nil {
		t.Fatal("expected error")
	}
}
