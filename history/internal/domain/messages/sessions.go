package messages

import (
	"time"

	"github.com/google/uuid"
)

type Session struct {
	ID                uuid.UUID
	SpaceID           uuid.UUID
	UserID            uuid.UUID
	Harness           string
	ExternalSessionID string
	FirstMessageAt    time.Time
	LastMessageAt     time.Time
	CreatedAt         time.Time
}
