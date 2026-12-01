package messages

import (
	"encoding/json"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
)

type Message struct {
	EventID    uuid.UUID
	SessionID  uuid.UUID
	Role       string
	Text       string
	Meta       json.RawMessage
	CapturedAt time.Time
	CreatedAt  time.Time
}

func (m Message) Validate() error {
	return validation.ValidateStruct(
		&m,
		validation.Field(
			&m.EventID,
			validation.Required,
			validation.NotIn(uuid.Nil).ErrorObject(validation.ErrRequired),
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
