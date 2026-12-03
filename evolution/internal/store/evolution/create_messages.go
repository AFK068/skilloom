package evolution

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/samber/lo"

	"github.com/AFK068/skilloom/evolution/internal/domain/messages"
)

//go:embed query/create_messages.sql
var createMessagesQuery string

func (s *Store) CreateMessages(ctx context.Context, msgs []messages.Message) error {
	if len(msgs) == 0 {
		return nil
	}

	_, err := s.deps.DB.Exec(
		ctx,
		createMessagesQuery,
		lo.Map(msgs, func(m messages.Message, _ int) uuid.UUID { return m.EventID }),
		lo.Map(msgs, func(m messages.Message, _ int) uuid.UUID { return m.SessionID }),
		lo.Map(msgs, func(m messages.Message, _ int) string { return m.Role }),
		lo.Map(msgs, func(m messages.Message, _ int) string { return m.Text }),
		lo.Map(msgs, func(m messages.Message, _ int) json.RawMessage {
			return lo.Ternary(len(m.Meta) > 0, m.Meta, json.RawMessage(nil))
		}),
		lo.Map(msgs, func(m messages.Message, _ int) time.Time { return m.CapturedAt }),
	)
	if err != nil {
		return fmt.Errorf("create messages: %w", err)
	}

	return nil
}
