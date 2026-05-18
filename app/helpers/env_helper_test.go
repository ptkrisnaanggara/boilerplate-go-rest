package helpers

import (
	"os"
	"testing"
)

func TestGetEnv(t *testing.T) {
	os.Setenv("TEST_KEY", "hello")
	defer os.Unsetenv("TEST_KEY")

	if got := GetEnv("TEST_KEY", "default"); got != "hello" {
		t.Errorf("got %s, want hello", got)
	}

	if got := GetEnv("NONEXISTENT_KEY", "fallback"); got != "fallback" {
		t.Errorf("got %s, want fallback", got)
	}
}

func TestGetEnvInt(t *testing.T) {
	os.Setenv("TEST_INT", "42")
	defer os.Unsetenv("TEST_INT")

	if got := GetEnvInt("TEST_INT", 0); got != 42 {
		t.Errorf("got %d, want 42", got)
	}

	// Default when not set
	if got := GetEnvInt("NONEXISTENT_INT", 99); got != 99 {
		t.Errorf("got %d, want 99", got)
	}

	// Invalid value returns default
	os.Setenv("TEST_INT_BAD", "not_a_number")
	defer os.Unsetenv("TEST_INT_BAD")
	if got := GetEnvInt("TEST_INT_BAD", 10); got != 10 {
		t.Errorf("got %d, want 10", got)
	}
}

func TestGetEnvBool(t *testing.T) {
	tests := []struct {
		value    string
		expected bool
	}{
		{"true", true},
		{"false", false},
		{"1", true},
		{"0", false},
		{"TRUE", true},
		{"FALSE", false},
	}

	for _, tt := range tests {
		os.Setenv("TEST_BOOL", tt.value)
		got := GetEnvBool("TEST_BOOL", false)
		if got != tt.expected {
			t.Errorf("GetEnvBool(%q) = %v, want %v", tt.value, got, tt.expected)
		}
	}
	os.Unsetenv("TEST_BOOL")

	// Default when not set
	if got := GetEnvBool("NONEXISTENT_BOOL", true); got != true {
		t.Errorf("got %v, want true", got)
	}

	// Invalid value returns default
	os.Setenv("TEST_BOOL_BAD", "maybe")
	defer os.Unsetenv("TEST_BOOL_BAD")
	if got := GetEnvBool("TEST_BOOL_BAD", false); got != false {
		t.Errorf("got %v, want false", got)
	}
}
