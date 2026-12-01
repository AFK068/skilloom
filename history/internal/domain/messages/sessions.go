package messages

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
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

func (s Session) Validate() error {
	return validation.ValidateStruct(
		&s,
		validation.Field(
			&s.SpaceID,
			validation.Required,
			validation.NotIn(uuid.Nil).ErrorObject(validation.ErrRequired),
		),
		validation.Field(
			&s.UserID,
			validation.Required,
			validation.NotIn(uuid.Nil).ErrorObject(validation.ErrRequired),
		),
		validation.Field(&s.Harness, validation.Required),
		validation.Field(&s.ExternalSessionID, validation.Required),
		validation.Field(&s.FirstMessageAt, validation.Required),
		validation.Field(&s.LastMessageAt, validation.Required),
	)
}
