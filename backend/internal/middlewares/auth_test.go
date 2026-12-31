package middlewares

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/golang-jwt/jwt/v5"
)

func validToken(secret string) string {
	claims := jwt.MapClaims{
		"userId": "user-123",
		"exp":    time.Now().Add(1 * time.Hour).Unix(),
		"iat":    time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, _ := token.SignedString([]byte(secret))
	return signed
}

func expiredToken(secret string) string {
	claims := jwt.MapClaims{
		"userId": "user-123",
		"exp":    time.Now().Add(-1 * time.Hour).Unix(),
		"iat":    time.Now().Add(-2 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, _ := token.SignedString([]byte(secret))
	return signed
}

func authRequest(headers map[string]string) events.APIGatewayCustomAuthorizerRequestTypeRequest {
	return events.APIGatewayCustomAuthorizerRequestTypeRequest{
		Headers:   headers,
		MethodArn: "arn:aws:execute-api:us-east-1:123456789:api/GET/resource",
	}
}

// assertBearerUnauthorized checks the authorizer fails with the exact
// "Unauthorized" error, which API Gateway maps to HTTP 401.
func assertBearerUnauthorized(t *testing.T, req events.APIGatewayCustomAuthorizerRequestTypeRequest) {
	t.Helper()
	resp, err := AuthorizeBearer(context.Background(), req)
	if !errors.Is(err, ErrAuthorizerUnauthorized) {
		t.Fatalf("err = %v, want ErrAuthorizerUnauthorized", err)
	}
	if err.Error() != "Unauthorized" {
		t.Errorf("err.Error() = %q, want %q", err.Error(), "Unauthorized")
	}
	if len(resp.PolicyDocument.Statement) != 0 {
		t.Errorf("unexpected policy: %+v", resp.PolicyDocument)
	}
}

func TestAuthorizeBearer_Valid(t *testing.T) {
	secret := "copa-guru-local-jwt-secret-key"
	t.Setenv("AUTH_JWT_SECRET", secret)

	req := authRequest(map[string]string{"Authorization": "Bearer " + validToken(secret)})
	resp, err := AuthorizeBearer(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.PolicyDocument.Statement[0].Effect != "Allow" {
		t.Errorf("Effect = %q, want Allow", resp.PolicyDocument.Statement[0].Effect)
	}
}

// The controllers identify the user through GetId, so the context returned by
// the authorizer must be what GetId reads.
func TestAuthorizeBearer_PassesUserIdToTheController(t *testing.T) {
	secret := "copa-guru-local-jwt-secret-key"
	t.Setenv("AUTH_JWT_SECRET", secret)

	req := authRequest(map[string]string{"Authorization": "Bearer " + validToken(secret)})
	resp, err := AuthorizeBearer(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got := GetId(events.APIGatewayProxyRequest{
		RequestContext: events.APIGatewayProxyRequestContext{Authorizer: resp.Context},
	})
	if got != "user-123" {
		t.Errorf("GetId() = %q, want user-123", got)
	}
}

func TestAuthorizeBearer_TokenWithoutUserId(t *testing.T) {
	secret := "copa-guru-local-jwt-secret-key"
	t.Setenv("AUTH_JWT_SECRET", secret)

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"exp": time.Now().Add(time.Hour).Unix(),
	})
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	assertBearerUnauthorized(t, authRequest(map[string]string{"Authorization": "Bearer " + signed}))
}

func TestAuthorizeBearer_NoHeader(t *testing.T) {
	req := authRequest(map[string]string{})
	assertBearerUnauthorized(t, req)
}

func TestAuthorizeBearer_NoBearerPrefix(t *testing.T) {
	req := authRequest(map[string]string{"Authorization": "Basic abc123"})
	assertBearerUnauthorized(t, req)
}

func TestAuthorizeBearer_ExpiredToken(t *testing.T) {
	secret := "copa-guru-local-jwt-secret-key"
	t.Setenv("AUTH_JWT_SECRET", secret)

	req := authRequest(map[string]string{"Authorization": "Bearer " + expiredToken(secret)})
	assertBearerUnauthorized(t, req)
}

func TestAuthorizeBearer_InvalidToken(t *testing.T) {
	t.Setenv("AUTH_JWT_SECRET", "copa-guru-local-jwt-secret-key")

	req := authRequest(map[string]string{"Authorization": "Bearer not-a-real-token"})
	assertBearerUnauthorized(t, req)
}

func TestAuthorizeBearer_WrongSecret(t *testing.T) {
	t.Setenv("AUTH_JWT_SECRET", "correct-secret")

	req := authRequest(map[string]string{"Authorization": "Bearer " + validToken("wrong-secret")})
	assertBearerUnauthorized(t, req)
}

func TestAuthorizeBearer_EmptySecret(t *testing.T) {
	t.Setenv("AUTH_JWT_SECRET", "")

	req := authRequest(map[string]string{"Authorization": "Bearer " + validToken("any")})
	assertBearerUnauthorized(t, req)
}

func TestAuthorizeBearer_XAuthHeader(t *testing.T) {
	secret := "copa-guru-local-jwt-secret-key"
	t.Setenv("AUTH_JWT_SECRET", secret)

	req := authRequest(map[string]string{"X-Auth": "Bearer " + validToken(secret)})
	resp, err := AuthorizeBearer(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.PolicyDocument.Statement[0].Effect != "Allow" {
		t.Errorf("Effect = %q, want Allow", resp.PolicyDocument.Statement[0].Effect)
	}
}

// --- Helper unit tests ---

func TestGetAuthHeader(t *testing.T) {
	tests := []struct {
		name    string
		headers map[string]string
		want    string
	}{
		{"Authorization", map[string]string{"Authorization": "Bearer abc"}, "Bearer abc"},
		{"authorization lowercase", map[string]string{"authorization": "Bearer abc"}, "Bearer abc"},
		{"X-Auth", map[string]string{"X-Auth": "Bearer abc"}, "Bearer abc"},
		{"x-auth lowercase", map[string]string{"x-auth": "Bearer abc"}, "Bearer abc"},
		{"empty", map[string]string{}, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := events.APIGatewayCustomAuthorizerRequestTypeRequest{Headers: tt.headers}
			got := getAuthHeader(req)
			if got != tt.want {
				t.Errorf("getAuthHeader() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGetBearerToken(t *testing.T) {
	tests := []struct {
		name      string
		auth      string
		wantOk    bool
		wantToken string
	}{
		{"valid bearer", "Bearer my-token", true, "my-token"},
		{"no prefix", "my-token", false, ""},
		{"basic auth", "Basic abc", false, ""},
		{"empty", "", false, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ok, token := getBearerToken(tt.auth)
			if ok != tt.wantOk {
				t.Errorf("ok = %v, want %v", ok, tt.wantOk)
			}
			if token != tt.wantToken {
				t.Errorf("token = %q, want %q", token, tt.wantToken)
			}
		})
	}
}
