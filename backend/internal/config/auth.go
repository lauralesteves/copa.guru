package config

import "os"

const (
	defaultJWTSecret = "copa-guru-local-jwt-secret-key"
)

func GetJWTSecret() string {
	if v := os.Getenv("AUTH_JWT_SECRET"); v != "" {
		return v
	}
	return defaultJWTSecret
}

func GetGoogleClientID() string {
	return os.Getenv("GOOGLE_CLIENT_ID")
}

func GetGoogleClientSecret() string {
	return os.Getenv("GOOGLE_CLIENT_SECRET")
}

// GetAdminUser returns the user accepted by the basic authorizer. There is no
// default: when unset, every admin request is denied.
func GetAdminUser() string {
	return os.Getenv("ADMIN_USER")
}

// GetAdminPassword returns the password accepted by the basic authorizer.
// There is no default: when unset, every admin request is denied.
func GetAdminPassword() string {
	return os.Getenv("ADMIN_PASSWORD")
}
