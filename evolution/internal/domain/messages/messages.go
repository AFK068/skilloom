package messages

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"

	"github.com/AFK068/skilloom/evolution/internal/domain/role"
)

type Message struct {
	// Unique event ID created by collector (PK)
	EventID uuid.UUID
	// Internal session ID from Postgres (sessions.id)
	SessionID uuid.UUID
	// Who sent the message: user or assistant
	Role role.Role
	// Message text from user or assistant
	Text string
	// Timestamp when collector captured the message
	CapturedAt time.Time
	// Timestamp when Postgres saved the row
	CreatedAt time.Time
}

func (m Message) Validate() error {
	return validation.ValidateStruct(
		&m,
		validation.Field(
			&m.EventID,
			validation.NotIn(uuid.Nil.String()).ErrorObject(validation.ErrRequired),
		),
		validation.Field(&m.Role, validation.Required),
		validation.Field(&m.Text, validation.Required),
		validation.Field(&m.CapturedAt, validation.Required),
	)
}

type Incoming struct {
	Session Session
	Message Message
}

func (i Incoming) Validate() error {
	return validation.ValidateStruct(
		&i,
		validation.Field(&i.Session),
		validation.Field(&i.Message),
	)
}
