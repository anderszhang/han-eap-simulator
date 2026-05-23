package utils

import "testing"

func TestConfigureJWTSecretRejectsShortSecret(t *testing.T) {
	if err := ConfigureJWTSecret("short"); err == nil {
		t.Fatal("ConfigureJWTSecret() accepted a short signing secret")
	}
}

func TestJWTUsesConfiguredSecret(t *testing.T) {
	const secret = "test-only-jwt-signing-secret-that-is-long-enough"
	if err := ConfigureJWTSecret(secret); err != nil {
		t.Fatalf("ConfigureJWTSecret() error = %v", err)
	}

	token, err := GenerateToken(3, 1, "admin")
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}
	claims, err := ParseToken(token)
	if err != nil {
		t.Fatalf("ParseToken() error = %v", err)
	}
	if claims.UserID != 3 || claims.RoleID != 1 || claims.Username != "admin" {
		t.Fatalf("ParseToken() claims = %+v", claims)
	}
}
