package middlewares

import (
	"context"
	"errors"

	"github.com/aws/aws-lambda-go/events"
)

// ErrAuthorizerUnauthorized makes API Gateway answer 401 Unauthorized. A
// Lambda authorizer must return exactly this error message: a Deny policy
// becomes 403 instead, which clients cannot tell apart from a forbidden
// action and so would not refresh an expired token.
var ErrAuthorizerUnauthorized = errors.New("Unauthorized")

// AuthorizeBearer accepts only bearer Token and passes its userId on in the
// authorizer context. Missing, invalid or expired tokens yield
// ErrAuthorizerUnauthorized (HTTP 401).
func AuthorizeBearer(ctx context.Context, request events.APIGatewayCustomAuthorizerRequestTypeRequest) (events.APIGatewayCustomAuthorizerResponse, error) {
	hasBearerToken, bearerToken := getBearerToken(getAuthHeader(request))

	if !hasBearerToken {
		return events.APIGatewayCustomAuthorizerResponse{}, ErrAuthorizerUnauthorized
	}

	userID, ok := userIDFromToken(bearerToken)
	if !ok {
		return events.APIGatewayCustomAuthorizerResponse{}, ErrAuthorizerUnauthorized
	}

	return allowPolicy(userID, request.MethodArn), nil
}

// AuthorizeBasic accepts only Basic credentials matching ADMIN_USER and
// ADMIN_PASSWORD. Credentials are never logged.
func AuthorizeBasic(ctx context.Context, request events.APIGatewayCustomAuthorizerRequestTypeRequest) (events.APIGatewayCustomAuthorizerResponse, error) {
	user, password, ok := getBasicCredentials(getAuthHeader(request))
	if !ok {
		return unauthorized(), nil
	}

	if !validateBasicCredentials(user, password) {
		return unauthorized(), nil
	}

	return allowPolicyFor(adminPrincipal, request.MethodArn), nil
}
