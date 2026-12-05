package middlewares

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/aws/aws-lambda-go/events"
)

// defaultHeaders returns a fresh header map for every response. The
// Access-Control-Allow-Origin header is set per request by WithCors.
func defaultHeaders() map[string]string {
	return map[string]string{
		"Content-Type":                 "application/json",
		"Access-Control-Allow-Headers": corsAllowHeaders,
		"Access-Control-Allow-Methods": corsAllowMethods,
	}
}

func GetId(request events.APIGatewayProxyRequest) string {
	var id string

	// Get from path
	id = request.PathParameters["id"]
	if id != "" {
		return id
	}

	id = request.PathParameters["userId"]
	if id != "" {
		return id
	}

	// Get from authorizer
	if auth, ok := request.RequestContext.Authorizer["userId"]; ok {
		if id, ok = auth.(string); ok {
			return id
		}
	}
	return id
}

func GetQueryString(request events.APIGatewayProxyRequest, param string) string {
	return request.QueryStringParameters[param]
}

func GetQueryStringInt(request events.APIGatewayProxyRequest, param string, defaultValue int64) int64 {
	result := defaultValue

	if value := GetQueryString(request, param); value != "" {
		if parsed, err := strconv.ParseInt(value, 10, 64); err == nil && parsed > 0 && parsed <= 100 {
			result = parsed
		}
	}

	return result
}

// GetQueryStringOffset parses a pagination offset: any integer >= 0, with no
// upper bound. Missing, invalid or negative values fall back to 0.
func GetQueryStringOffset(request events.APIGatewayProxyRequest, param string) int64 {
	if value := GetQueryString(request, param); value != "" {
		if parsed, err := strconv.ParseInt(value, 10, 64); err == nil && parsed >= 0 {
			return parsed
		}
	}
	return 0
}

func SuccessResponse(data interface{}, statusCode int) events.APIGatewayProxyResponse {
	resp := events.APIGatewayProxyResponse{
		StatusCode: statusCode,
		Headers:    defaultHeaders(),
	}
	if data != nil {
		body, _ := json.Marshal(data)
		resp.Body = string(body)
	}
	return resp
}

func BadRequestResponse(errs []string) events.APIGatewayProxyResponse {
	body, _ := json.Marshal(map[string]interface{}{"errors": errs})
	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusBadRequest,
		Headers:    defaultHeaders(),
		Body:       string(body),
	}
}

func NotFoundResponse(entity string) events.APIGatewayProxyResponse {
	body, _ := json.Marshal(map[string]string{"error": entity + " not found"})
	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusNotFound,
		Body:       string(body),
		Headers:    defaultHeaders(),
	}
}

func UnauthorizedResponse() events.APIGatewayProxyResponse {
	body, _ := json.Marshal(map[string]string{"error": "unauthorized"})
	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusUnauthorized,
		Body:       string(body),
		Headers:    defaultHeaders(),
	}
}

func ForbiddenResponse(message string) events.APIGatewayProxyResponse {
	body, _ := json.Marshal(map[string]string{"error": message})
	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusForbidden,
		Body:       string(body),
		Headers:    defaultHeaders(),
	}
}

func ServiceErrorResponse(svcErr *ServiceError) events.APIGatewayProxyResponse {
	body, _ := json.Marshal(map[string]string{"error": svcErr.Message})
	return events.APIGatewayProxyResponse{
		StatusCode: int(svcErr.Code),
		Body:       string(body),
		Headers:    defaultHeaders(),
	}
}

func HandleServiceError(err error) events.APIGatewayProxyResponse {
	var svcErr *ServiceError
	if errors.As(err, &svcErr) {
		return ServiceErrorResponse(svcErr)
	}
	body, _ := json.Marshal(map[string]string{"error": "internal server error"})
	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusInternalServerError,
		Body:       string(body),
		Headers:    defaultHeaders(),
	}
}
