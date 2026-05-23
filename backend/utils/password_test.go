package utils

import "testing"

func TestPasswordHashAndVerify(t *testing.T) {
	hash, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}
	if hash == "correct horse battery staple" {
		t.Fatal("HashPassword() returned the plaintext password")
	}
	if !IsHashedPassword(hash) {
		t.Fatal("IsHashedPassword() = false for bcrypt hash")
	}
	if !VerifyPassword(hash, "correct horse battery staple") {
		t.Fatal("VerifyPassword() = false for matching password")
	}
	if VerifyPassword(hash, "wrong password") {
		t.Fatal("VerifyPassword() = true for mismatching password")
	}
}

func TestPlaintextIsNotAcceptedAsPasswordHash(t *testing.T) {
	if IsHashedPassword("legacy-plaintext") {
		t.Fatal("IsHashedPassword() = true for plaintext")
	}
	if VerifyPassword("legacy-plaintext", "legacy-plaintext") {
		t.Fatal("VerifyPassword() accepted plaintext storage")
	}
}
