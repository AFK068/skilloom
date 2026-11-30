package messages

import (
	"encoding/json"
	"time"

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

type Incoming struct {
	Session Session
	Message Message
}
