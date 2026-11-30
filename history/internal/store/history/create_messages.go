package history

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/AFK068/skilloom/history/internal/domain/messages"
)

//go:embed query/create_messages.sql
var createMessagesQuery string

func (s *Store) CreateMessages(ctx context.Context, msgs []messages.Message) error {
	if len(msgs) == 0 {
		return nil
	}

	eventIDs := make([]uuid.UUID, len(msgs))
	sessionIDs := make([]uuid.UUID, len(msgs))
	roles := make([]string, len(msgs))
	texts := make([]string, len(msgs))
	metas := make([]json.RawMessage, len(msgs))
	capturedAts := make([]time.Time, len(msgs))

	for i, msg := range msgs {
		eventIDs[i] = msg.EventID
		sessionIDs[i] = msg.SessionID
		roles[i] = msg.Role
		texts[i] = msg.Text
		if len(msg.Meta) > 0 {
			metas[i] = msg.Meta
		}
		capturedAts[i] = msg.CapturedAt
	}

	_, err := s.DB.Exec(
		ctx,
		createMessagesQuery,
		eventIDs,
		sessionIDs,
		roles,
		texts,
		metas,
		capturedAts,
	)
	if err != nil {
		return fmt.Errorf("create messages: %w", err)
	}

	return nil
}
