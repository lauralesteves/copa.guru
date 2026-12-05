package middlewares

import (
	"context"
	"encoding/base64"
	"testing"
)

func basicHeader(user, password string) string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(user+":"+password))
}

func setAdminCredentials(t *testing.T, user, password string) {
	t.Helper()
	t.Setenv("ADMIN_USER", user)
	t.Setenv("ADMIN_PASSWORD", password)
}

func TestAuthorizeBasic(t *testing.T) {
	tests := []struct {
		name          string
		adminUser     string
		adminPassword string
		headers       map[string]string
		wantEffect    string
	}{
		{"valid", "admin", "s3cret", map[string]string{"Authorization": basicHeader("admin", "s3cret")}, "Allow"},
		{"lowercase header", "admin", "s3cret", map[string]string{"authorization": basicHeader("admin", "s3cret")}, "Allow"},
		{"password with colon", "admin", "s3:cr:et", map[string]string{"Authorization": basicHeader("admin", "s3:cr:et")}, "Allow"},
		{"wrong password", "admin", "s3cret", map[string]string{"Authorization": basicHeader("admin", "wrong")}, "Deny"},
		{"wrong user", "admin", "s3cret", map[string]string{"Authorization": basicHeader("root", "s3cret")}, "Deny"},
		{"password prefix", "admin", "s3cret", map[string]string{"Authorization": basicHeader("admin", "s3c")}, "Deny"},
		{"no header", "admin", "s3cret", map[string]string{}, "Deny"},
		{"bearer scheme", "admin", "s3cret", map[string]string{"Authorization": "Bearer abc"}, "Deny"},
		{"invalid base64", "admin", "s3cret", map[string]string{"Authorization": "Basic !!!"}, "Deny"},
		{"missing colon", "admin", "s3cret", map[string]string{"Authorization": "Basic " + base64.StdEncoding.EncodeToString([]byte("admins3cret"))}, "Deny"},
		{"unset admin credentials", "", "", map[string]string{"Authorization": basicHeader("", "")}, "Deny"},
		{"unset admin password", "admin", "", map[string]string{"Authorization": basicHeader("admin", "")}, "Deny"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setAdminCredentials(t, tt.adminUser, tt.adminPassword)

			resp, err := AuthorizeBasic(context.Background(), authRequest(tt.headers))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got := resp.PolicyDocument.Statement[0].Effect; got != tt.wantEffect {
				t.Errorf("Effect = %q, want %q", got, tt.wantEffect)
			}
		})
	}
}

func TestAuthorizeBasic_AllowPolicy(t *testing.T) {
	setAdminCredentials(t, "admin", "s3cret")

	req := authRequest(map[string]string{"Authorization": basicHeader("admin", "s3cret")})
	resp, _ := AuthorizeBasic(context.Background(), req)

	if resp.PrincipalID != "admin" {
		t.Errorf("PrincipalID = %q, want admin", resp.PrincipalID)
	}
	if got := resp.PolicyDocument.Statement[0].Resource[0]; got != req.MethodArn {
		t.Errorf("Resource = %q, want %q", got, req.MethodArn)
	}
}

func TestGetBasicCredentials(t *testing.T) {
	tests := []struct {
		name         string
		header       string
		wantUser     string
		wantPassword string
		wantOK       bool
	}{
		{"valid", basicHeader("admin", "s3cret"), "admin", "s3cret", true},
		{"case insensitive scheme", "basic " + base64.StdEncoding.EncodeToString([]byte("admin:s3cret")), "admin", "s3cret", true},
		{"empty password", basicHeader("admin", ""), "admin", "", true},
		{"empty", "", "", "", false},
		{"scheme only", "Basic", "", "", false},
		{"bearer", "Bearer abc", "", "", false},
		{"invalid base64", "Basic @@@", "", "", false},
		{"no colon", "Basic " + base64.StdEncoding.EncodeToString([]byte("admin")), "", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, password, ok := getBasicCredentials(tt.header)
			if ok != tt.wantOK || user != tt.wantUser || password != tt.wantPassword {
				t.Errorf("getBasicCredentials(%q) = (%q, %q, %v), want (%q, %q, %v)",
					tt.header, user, password, ok, tt.wantUser, tt.wantPassword, tt.wantOK)
			}
		})
	}
}
