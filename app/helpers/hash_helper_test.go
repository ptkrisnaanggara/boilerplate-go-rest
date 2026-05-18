package helpers

import (
	"testing"
)

func TestHashPassword(t *testing.T) {
	password := "mysecretpassword"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword() error: %v", err)
	}

	if hash == "" {
		t.Error("HashPassword() returned empty string")
	}

	if hash == password {
		t.Error("HashPassword() returned plaintext password")
	}

	// Hash should be different each time (bcrypt uses random salt)
	hash2, _ := HashPassword(password)
	if hash == hash2 {
		t.Error("HashPassword() should produce different hashes for same input")
	}
}

func TestCheckPassword(t *testing.T) {
	password := "mysecretpassword"
	hash, _ := HashPassword(password)

	// Correct password
	if !CheckPassword(password, hash) {
		t.Error("CheckPassword() should return true for correct password")
	}

	// Wrong password
	if CheckPassword("wrongpassword", hash) {
		t.Error("CheckPassword() should return false for wrong password")
	}

	// Empty password
	if CheckPassword("", hash) {
		t.Error("CheckPassword() should return false for empty password")
	}
}

func TestHashPasswordEmpty(t *testing.T) {
	// Empty password should still hash (bcrypt allows it)
	hash, err := HashPassword("")
	if err != nil {
		t.Fatalf("HashPassword('') error: %v", err)
	}
	if hash == "" {
		t.Error("HashPassword('') should still produce a hash")
	}
	if !CheckPassword("", hash) {
		t.Error("CheckPassword should match empty password with its hash")
	}
}
