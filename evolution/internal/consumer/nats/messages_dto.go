package natscons

import (
	"time"

	"github.com/google/uuid"

	"github.com/AFK068/skilloom/evolution/internal/domain/harness"
	"github.com/AFK068/skilloom/evolution/internal/domain/messages"
	"github.com/AFK068/skilloom/evolution/internal/domain/role"
)

type messagePayload struct {
	EventID    uuid.UUID `json:"event_id"`
	UserID     uuid.UUID `json:"user_id"`
	SpaceID    uuid.UUID `json:"space_id"`
	Harness    string    `json:"harness"`
	SessionID  string    `json:"session_id"`
	Role       string    `json:"role"`
	Text       string    `json:"text"`
	CapturedAt time.Time `json:"captured_at"`
}

func (p messagePayload) toDomain() messages.Incoming {
	return messages.Incoming{
		Session: messages.Session{
			SpaceID:           p.SpaceID,
			UserID:            p.UserID,
			Harness:           harness.Harness(p.Harness),
			ExternalSessionID: p.SessionID,
			FirstMessageAt:    p.CapturedAt,
			LastMessageAt:     p.CapturedAt,
		},
		Message: messages.Message{
			EventID:    p.EventID,
			Role:       role.Role(p.Role),
			Text:       p.Text,
			CapturedAt: p.CapturedAt,
		},
	}
}
