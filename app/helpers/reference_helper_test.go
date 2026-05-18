package helpers

import (
	"testing"
	"time"
)

func TestGenerateReference(t *testing.T) {
	ref1 := GenerateReference()
	ref2 := GenerateReference()

	if ref1 == "" {
		t.Error("GenerateReference() returned empty string")
	}
	if ref1 == ref2 {
		t.Error("GenerateReference() should produce unique values")
	}
	// UUID format: 8-4-4-4-12
	if len(ref1) != 36 {
		t.Errorf("got length %d, want 36 (UUID format)", len(ref1))
	}
}

func TestNowTimestamp(t *testing.T) {
	before := time.Now().Unix()
	ts := NowTimestamp()
	after := time.Now().Unix()

	if ts < before || ts > after {
		t.Errorf("NowTimestamp() = %d, not between %d and %d", ts, before, after)
	}
}

func TestNowTime(t *testing.T) {
	before := time.Now()
	now := NowTime()
	after := time.Now()

	if now.Before(before) || now.After(after) {
		t.Error("NowTime() returned time outside expected range")
	}
}

func TestParseDate(t *testing.T) {
	// Valid date
	result, err := ParseDate("2024-06-15")
	if err != nil {
		t.Fatalf("ParseDate() error: %v", err)
	}
	if result.Year() != 2024 || result.Month() != 6 || result.Day() != 15 {
		t.Errorf("got %v, want 2024-06-15", result)
	}

	// Invalid date
	_, err = ParseDate("not-a-date")
	if err == nil {
		t.Error("ParseDate() should fail for invalid date")
	}

	// Wrong format
	_, err = ParseDate("15/06/2024")
	if err == nil {
		t.Error("ParseDate() should fail for wrong format")
	}
}

func TestFormatDateTime(t *testing.T) {
	ts := time.Date(2024, 6, 15, 10, 30, 0, 0, time.UTC)
	result := FormatDateTime(ts)
	expected := "2024-06-15T10:30:00Z"
	if result != expected {
		t.Errorf("got %s, want %s", result, expected)
	}
}
