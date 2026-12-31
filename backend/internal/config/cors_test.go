package config

import (
	"reflect"
	"testing"
)

func TestGetCorsAllowedOrigins(t *testing.T) {
	tests := []struct {
		name string
		env  string
		want []string
	}{
		{"unset uses defaults", "", DefaultCorsAllowedOrigins},
		{"blank uses defaults", " , ", DefaultCorsAllowedOrigins},
		{"single origin", "https://copa.guru", []string{"https://copa.guru"}},
		{
			"trims spaces and trailing slash",
			" https://copa.guru/ , http://localhost:5006,",
			[]string{"https://copa.guru", "http://localhost:5006"},
		},
		{"wildcard", "*", []string{"*"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("CORS_ALLOWED_ORIGINS", tc.env)
			if got := GetCorsAllowedOrigins(); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("GetCorsAllowedOrigins() = %v, want %v", got, tc.want)
			}
		})
	}
}
