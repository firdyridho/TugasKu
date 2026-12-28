package uuidutil

import (
	"github.com/google/uuid"
)

// NewV7 generates a time-ordered UUIDv7 for primary keys.
func NewV7() (uuid.UUID, error) {
	return uuid.NewV7()
}
