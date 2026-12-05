package middlewares

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/golang-jwt/jwt/v5"
	"github.com/lauralesteves/copa-guru-backend/internal/config"
)

const (
	bearerPrefix   = "Bearer "
	basicPrefix    = "Basic "
	adminPrincipal = "admin"
)

func allowPolicy(methodArn string) events.APIGatewayCustomAuthorizerResponse {
	return allowPolicyFor("user", methodArn)
}

func allowPolicyFor(principalID, methodArn string) events.APIGatewayCustomAuthorizerResponse {
	return events.APIGatewayCustomAuthorizerResponse{
		PrincipalID: principalID,
		PolicyDocument: events.APIGatewayCustomAuthorizerPolicy{
			Version: "2012-10-17",
			Statement: []events.IAMPolicyStatement{
				{
					Action:   []string{"execute-api:Invoke"},
					Effect:   "Allow",
					Resource: []string{methodArn},
				},
			},
		},
	}
}

func unauthorized() events.APIGatewayCustomAuthorizerResponse {
	return events.APIGatewayCustomAuthorizerResponse{
		PrincipalID: "user",
		PolicyDocument: events.APIGatewayCustomAuthorizerPolicy{
			Version: "2012-10-17",
			Statement: []events.IAMPolicyStatement{
				{
					Action:   []string{"execute-api:Invoke"},
					Effect:   "Deny",
					Resource: []string{"*"},
				},
			},
		},
	}
}

func getAuthHeader(request events.APIGatewayCustomAuthorizerRequestTypeRequest) string {
	for _, key := range []string{"X-Auth", "x-auth", "Authorization", "authorization"} {
		if auth := request.Headers[key]; auth != "" {
			return auth
		}
	}
	return ""
}

func getBearerToken(auth string) (bool, string) {
	if !strings.HasPrefix(auth, bearerPrefix) {
		return false, ""
	}

	return true, auth[len(bearerPrefix):]
}

func validateBearerToken(tokenString string) bool {
	secret := config.GetJWTSecret()
	if secret == "" {
		return false
	}

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(secret), nil
	})

	return err == nil && token.Valid
}

// getBasicCredentials decodes an "Authorization: Basic base64(user:password)"
// header. The scheme is matched case insensitively, as RFC 7617 allows.
func getBasicCredentials(auth string) (string, string, bool) {
	if len(auth) < len(basicPrefix) || !strings.EqualFold(auth[:len(basicPrefix)], basicPrefix) {
		return "", "", false
	}

	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(auth[len(basicPrefix):]))
	if err != nil {
		return "", "", false
	}

	user, password, ok := strings.Cut(string(decoded), ":")
	if !ok {
		return "", "", false
	}
	return user, password, true
}

// validateBasicCredentials compares the credentials with ADMIN_USER and
// ADMIN_PASSWORD in constant time. Both sides are hashed first so neither the
// content nor the length of the expected values leaks through timing, and
// both comparisons always run. Unset admin credentials deny every request.
func validateBasicCredentials(user, password string) bool {
	expectedUser := config.GetAdminUser()
	expectedPassword := config.GetAdminPassword()
	if expectedUser == "" || expectedPassword == "" {
		return false
	}

	userMatch := constantTimeEqual(user, expectedUser)
	passwordMatch := constantTimeEqual(password, expectedPassword)
	return userMatch&passwordMatch == 1
}

func constantTimeEqual(a, b string) int {
	hashA := sha256.Sum256([]byte(a))
	hashB := sha256.Sum256([]byte(b))
	return subtle.ConstantTimeCompare(hashA[:], hashB[:])
}
