package natscons

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/AFK068/skilloom/evolution/internal/domain/messages"
)

type messagePayload struct {
	EventID    uuid.UUID       `json:"event_id"`
	UserID     uuid.UUID       `json:"user_id"`
	SpaceID    uuid.UUID       `json:"space_id"`
	Harness    string          `json:"harness"`
	SessionID  string          `json:"session_id"`
	Role       string          `json:"role"`
	Text       string          `json:"text"`
	CapturedAt time.Time       `json:"captured_at"`
	Meta       json.RawMessage `json:"meta,omitempty"`
}

func (p messagePayload) toDomain() messages.Incoming {
	return messages.Incoming{
		Session: messages.Session{
			SpaceID:           p.SpaceID,
			UserID:            p.UserID,
			Harness:           p.Harness,
			ExternalSessionID: p.SessionID,
			FirstMessageAt:    p.CapturedAt,
			LastMessageAt:     p.CapturedAt,
		},
		Message: messages.Message{
			EventID:    p.EventID,
			Role:       p.Role,
			Text:       p.Text,
			Meta:       p.Meta,
			CapturedAt: p.CapturedAt,
		},
	}
}
