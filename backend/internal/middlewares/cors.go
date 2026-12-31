package middlewares

import (
	"net/http"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/lauralesteves/copa-guru-backend/internal/config"
)

const (
	corsAllowHeaders = "Content-Type,Authorization"
	corsAllowMethods = "GET,POST,PUT,PATCH,DELETE,OPTIONS"
	// corsMaxAge lets browsers cache a preflight for 10 minutes.
	corsMaxAge = "600"
)

// APIHandler is the signature of every API Gateway proxy handler.
type APIHandler func(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error)

// AllowedOrigin returns the value for Access-Control-Allow-Origin given the
// request Origin and the allowed list, or "" when the origin is not allowed.
// A "*" entry in the list allows any origin.
func AllowedOrigin(origin string, allowed []string) string {
	for _, a := range allowed {
		if a == "*" {
			return "*"
		}
		if origin != "" && a == origin {
			return origin
		}
	}
	return ""
}

// RequestOrigin returns the Origin header of the request, matched
// case-insensitively because API Gateway keeps the casing sent by the client.
func RequestOrigin(request events.APIGatewayProxyRequest) string {
	for k, v := range request.Headers {
		if strings.EqualFold(k, "Origin") {
			return v
		}
	}
	for k, v := range request.MultiValueHeaders {
		if strings.EqualFold(k, "Origin") && len(v) > 0 {
			return v[0]
		}
	}
	return ""
}

// WithCors wraps an API handler so that its responses carry
// Access-Control-Allow-Origin only for origins in CORS_ALLOWED_ORIGINS.
func WithCors(handler APIHandler) APIHandler {
	return WithAllowedOrigins(config.GetCorsAllowedOrigins(), handler)
}

// WithAllowedOrigins is WithCors with an explicit allowed origin list.
func WithAllowedOrigins(allowed []string, handler APIHandler) APIHandler {
	return func(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
		resp, err := handler(request)
		if err != nil {
			return resp, err
		}
		return applyCors(resp, AllowedOrigin(RequestOrigin(request), allowed)), nil
	}
}

// PreflightHandler answers OPTIONS requests. Allowed origins get the CORS
// headers; any other origin gets a bare 204, which the browser rejects.
func PreflightHandler(allowed []string) APIHandler {
	return func(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
		resp := events.APIGatewayProxyResponse{
			StatusCode: http.StatusNoContent,
			Headers:    map[string]string{"Vary": "Origin"},
		}
		if origin := AllowedOrigin(RequestOrigin(request), allowed); origin != "" {
			resp.Headers["Access-Control-Allow-Origin"] = origin
			resp.Headers["Access-Control-Allow-Headers"] = corsAllowHeaders
			resp.Headers["Access-Control-Allow-Methods"] = corsAllowMethods
			resp.Headers["Access-Control-Max-Age"] = corsMaxAge
		}
		return resp, nil
	}
}

// applyCors sets the CORS origin headers on a copy of the response headers,
// so a map shared between responses is never mutated.
func applyCors(resp events.APIGatewayProxyResponse, origin string) events.APIGatewayProxyResponse {
	headers := make(map[string]string, len(resp.Headers)+2)
	for k, v := range resp.Headers {
		headers[k] = v
	}
	delete(headers, "Access-Control-Allow-Origin")
	if origin != "" {
		headers["Access-Control-Allow-Origin"] = origin
		if _, ok := headers["Access-Control-Allow-Headers"]; !ok {
			headers["Access-Control-Allow-Headers"] = corsAllowHeaders
		}
		if _, ok := headers["Access-Control-Allow-Methods"]; !ok {
			headers["Access-Control-Allow-Methods"] = corsAllowMethods
		}
	}
	headers["Vary"] = "Origin"
	resp.Headers = headers
	return resp
}
