package types

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type VersionMetadata struct {
	VersionID string `json:"version_id"`
	Timestamp string `json:"timestamp"`
	Author    string `json:"author"`
	Message   string `json:"message"`
}

type Version struct {
	Metadata VersionMetadata `json:"metadata"`
	Diff     string          `json:"diff"`
}

func NewVersionMetadata(author string, message string) VersionMetadata {
	return VersionMetadata{
		VersionID: GenerateUUIDV7(),
		Timestamp: time.Now().Format(time.RFC3339),
		Author:    author,
		Message:   message,
	}
}

func NewVersion(author string, message string, diff string) Version {
	return Version{
		Metadata: NewVersionMetadata(author, message),
		Diff:     diff,
	}
}

// GenerateUUIDV7 generates a time-sortable UUID (UUIDv7 is not yet standard, so this is a best-effort approximation)
func GenerateUUIDV7() string {
	// Use current timestamp in milliseconds
	ts := time.Now().UnixMilli()
	// Generate a random UUID (v4)
	u := uuid.New()
	// Combine timestamp and random UUID for uniqueness and sortability
	return fmt.Sprintf("%x-%s", ts, u.String()[9:])
}
