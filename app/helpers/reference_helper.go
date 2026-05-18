package helpers

import (
	"time"

	"github.com/google/uuid"
)

// GenerateReference generates a random UUID string
func GenerateReference() string {
	return uuid.New().String()
}

// NowTimestamp returns current Unix timestamp in seconds
func NowTimestamp() int64 {
	return time.Now().Unix()
}

// NowTime returns current time
func NowTime() time.Time {
	return time.Now()
}

// ParseDate parses a date string and returns time.Time
func ParseDate(dateStr string) (time.Time, error) {
	return time.Parse("2006-01-02", dateStr)
}

// FormatDateTime formats time to RFC3339
func FormatDateTime(t time.Time) string {
	return t.Format(time.RFC3339)
}
