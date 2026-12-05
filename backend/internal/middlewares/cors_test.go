package middlewares

import (
	"errors"
	"net/http"
	"testing"

	"github.com/aws/aws-lambda-go/events"
)

var testAllowed = []string{"https://copa.guru", "https://www.copa.guru", "http://localhost:5006"}

func requestWithOrigin(key, origin string) events.APIGatewayProxyRequest {
	return events.APIGatewayProxyRequest{Headers: map[string]string{key: origin}}
}

func TestAllowedOrigin(t *testing.T) {
	tests := []struct {
		name    string
		origin  string
		allowed []string
		want    string
	}{
		{"apex allowed", "https://copa.guru", testAllowed, "https://copa.guru"},
		{"www allowed", "https://www.copa.guru", testAllowed, "https://www.copa.guru"},
		{"localhost allowed", "http://localhost:5006", testAllowed, "http://localhost:5006"},
		{"other origin", "https://evil.example", testAllowed, ""},
		{"scheme must match", "http://copa.guru", testAllowed, ""},
		{"suffix trick", "https://copa.guru.evil.example", testAllowed, ""},
		{"no origin", "", testAllowed, ""},
		{"wildcard", "https://any.example", []string{"*"}, "*"},
		{"empty list", "https://copa.guru", nil, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := AllowedOrigin(tc.origin, tc.allowed); got != tc.want {
				t.Errorf("AllowedOrigin(%q) = %q, want %q", tc.origin, got, tc.want)
			}
		})
	}
}

func TestRequestOrigin_CaseInsensitive(t *testing.T) {
	for _, key := range []string{"Origin", "origin", "ORIGIN"} {
		if got := RequestOrigin(requestWithOrigin(key, "https://copa.guru")); got != "https://copa.guru" {
			t.Errorf("RequestOrigin with header %q = %q", key, got)
		}
	}

	mv := events.APIGatewayProxyRequest{MultiValueHeaders: map[string][]string{"origin": {"https://copa.guru"}}}
	if got := RequestOrigin(mv); got != "https://copa.guru" {
		t.Errorf("RequestOrigin from multi-value headers = %q", got)
	}
}

func TestWithAllowedOrigins(t *testing.T) {
	inner := func(events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
		return SuccessResponse(map[string]string{"status": "ok"}, http.StatusOK), nil
	}
	handler := WithAllowedOrigins(testAllowed, inner)

	t.Run("allowed origin is reflected", func(t *testing.T) {
		resp, err := handler(requestWithOrigin("origin", "https://copa.guru"))
		if err != nil {
			t.Fatal(err)
		}
		if got := resp.Headers["Access-Control-Allow-Origin"]; got != "https://copa.guru" {
			t.Errorf("Access-Control-Allow-Origin = %q, want https://copa.guru", got)
		}
		if resp.Headers["Vary"] != "Origin" {
			t.Error("missing Vary: Origin")
		}
		if resp.Headers["Content-Type"] != "application/json" {
			t.Error("lost Content-Type")
		}
	})

	t.Run("disallowed origin gets no allow-origin", func(t *testing.T) {
		resp, _ := handler(requestWithOrigin("Origin", "https://evil.example"))
		if _, ok := resp.Headers["Access-Control-Allow-Origin"]; ok {
			t.Error("Access-Control-Allow-Origin set for a disallowed origin")
		}
		if resp.StatusCode != http.StatusOK {
			t.Errorf("StatusCode = %d, want 200", resp.StatusCode)
		}
	})

	t.Run("handler without headers", func(t *testing.T) {
		bare := WithAllowedOrigins(testAllowed, func(events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
			return events.APIGatewayProxyResponse{StatusCode: http.StatusOK}, nil
		})
		resp, _ := bare(requestWithOrigin("Origin", "https://www.copa.guru"))
		if resp.Headers["Access-Control-Allow-Origin"] != "https://www.copa.guru" {
			t.Error("missing Access-Control-Allow-Origin")
		}
		if resp.Headers["Access-Control-Allow-Headers"] == "" || resp.Headers["Access-Control-Allow-Methods"] == "" {
			t.Error("missing Access-Control-Allow-Headers/Methods")
		}
	})

	t.Run("does not mutate shared header map", func(t *testing.T) {
		shared := map[string]string{"Content-Type": "application/json"}
		h := WithAllowedOrigins(testAllowed, func(events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
			return events.APIGatewayProxyResponse{StatusCode: http.StatusOK, Headers: shared}, nil
		})
		_, _ = h(requestWithOrigin("Origin", "https://copa.guru"))
		if len(shared) != 1 {
			t.Errorf("shared header map mutated: %v", shared)
		}
	})

	t.Run("error is passed through", func(t *testing.T) {
		failing := WithAllowedOrigins(testAllowed, func(events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
			return events.APIGatewayProxyResponse{}, errors.New("boom")
		})
		if _, err := failing(requestWithOrigin("Origin", "https://copa.guru")); err == nil {
			t.Error("expected error")
		}
	})
}

func TestWithCors_ReadsEnv(t *testing.T) {
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://staging.copa.guru")
	handler := WithCors(func(events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
		return SuccessResponse(nil, http.StatusNoContent), nil
	})

	resp, _ := handler(requestWithOrigin("Origin", "https://staging.copa.guru"))
	if resp.Headers["Access-Control-Allow-Origin"] != "https://staging.copa.guru" {
		t.Errorf("Access-Control-Allow-Origin = %q", resp.Headers["Access-Control-Allow-Origin"])
	}
	resp, _ = handler(requestWithOrigin("Origin", "https://copa.guru"))
	if _, ok := resp.Headers["Access-Control-Allow-Origin"]; ok {
		t.Error("origin outside CORS_ALLOWED_ORIGINS was allowed")
	}
}

func TestPreflightHandler(t *testing.T) {
	handler := PreflightHandler(testAllowed)

	resp, err := handler(requestWithOrigin("Origin", "https://www.copa.guru"))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("StatusCode = %d, want 204", resp.StatusCode)
	}
	want := map[string]string{
		"Access-Control-Allow-Origin":  "https://www.copa.guru",
		"Access-Control-Allow-Headers": "Content-Type,Authorization",
		"Access-Control-Allow-Methods": "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		"Access-Control-Max-Age":       "600",
		"Vary":                         "Origin",
	}
	for k, v := range want {
		if resp.Headers[k] != v {
			t.Errorf("%s = %q, want %q", k, resp.Headers[k], v)
		}
	}

	resp, _ = handler(requestWithOrigin("Origin", "https://evil.example"))
	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("StatusCode = %d, want 204", resp.StatusCode)
	}
	if _, ok := resp.Headers["Access-Control-Allow-Origin"]; ok {
		t.Error("preflight allowed a disallowed origin")
	}
}
