package middlewares

import (
	"context"

	"github.com/aws/aws-lambda-go/events"
)

// AuthorizeBearer accepts only bearer Token
func AuthorizeBearer(ctx context.Context, request events.APIGatewayCustomAuthorizerRequestTypeRequest) (events.APIGatewayCustomAuthorizerResponse, error) {
	hasBearerToken, bearerToken := getBearerToken(getAuthHeader(request))

	if !hasBearerToken {
		return unauthorized(), nil
	}

	if !validateBearerToken(bearerToken) {
		return unauthorized(), nil
	}

	return allowPolicy(request.MethodArn), nil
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
