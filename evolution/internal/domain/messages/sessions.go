package messages

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"

	"github.com/AFK068/skilloom/evolution/internal/domain/harness"
)

type Session struct {
	// Internal session ID created by Postgres
	ID uuid.UUID
	// Workspace ID from auth token in ingest
	SpaceID uuid.UUID
	// User ID from auth token in ingest
	UserID uuid.UUID
	// AI agent name from collector (claude, codex)
	Harness harness.Harness
	// Session ID given by the AI agent
	ExternalSessionID string
	// Timestamp of the first message in this session
	FirstMessageAt time.Time
	// Timestamp of the last message in this session
	LastMessageAt time.Time
	// Timestamp when Postgres created the row
	CreatedAt time.Time
}

func (s Session) Validate() error {
	return validation.ValidateStruct(
		&s,
		validation.Field(
			&s.SpaceID,
			validation.NotIn(uuid.Nil.String()).ErrorObject(validation.ErrRequired),
		),
		validation.Field(
			&s.UserID,
			validation.NotIn(uuid.Nil.String()).ErrorObject(validation.ErrRequired),
		),
		validation.Field(&s.Harness, validation.Required),
		validation.Field(&s.ExternalSessionID, validation.Required),
		validation.Field(&s.FirstMessageAt, validation.Required),
		validation.Field(&s.LastMessageAt, validation.Required),
	)
}
