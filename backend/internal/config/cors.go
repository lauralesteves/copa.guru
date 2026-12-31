package config

import (
	"os"
	"strings"
)

// DefaultCorsAllowedOrigins is used when CORS_ALLOWED_ORIGINS is unset: the
// production site (apex and www) and the frontend dev server.
var DefaultCorsAllowedOrigins = []string{
	"https://copa.guru",
	"https://www.copa.guru",
	"http://localhost:5006",
}

// GetCorsAllowedOrigins returns the origins allowed to call the API, read from
// the comma-separated CORS_ALLOWED_ORIGINS. Blank entries are dropped and an
// unset or blank variable falls back to DefaultCorsAllowedOrigins.
func GetCorsAllowedOrigins() []string {
	var origins []string
	for _, o := range strings.Split(os.Getenv("CORS_ALLOWED_ORIGINS"), ",") {
		if o = strings.TrimRight(strings.TrimSpace(o), "/"); o != "" {
			origins = append(origins, o)
		}
	}
	if len(origins) == 0 {
		return append([]string(nil), DefaultCorsAllowedOrigins...)
	}
	return origins
}
