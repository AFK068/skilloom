package messages

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/samber/lo"

	"github.com/AFK068/skilloom/evolution/internal/domain/harness"
	domain "github.com/AFK068/skilloom/evolution/internal/domain/messages"
)

type sessionKey struct {
	spaceID           uuid.UUID
	userID            uuid.UUID
	harness           harness.Harness
	externalSessionID string
}

func keyOf(s domain.Session) sessionKey {
	return sessionKey{
		spaceID:           s.SpaceID,
		userID:            s.UserID,
		harness:           s.Harness,
		externalSessionID: s.ExternalSessionID,
	}
}

func (s *Service) SaveMessages(ctx context.Context, incoming []domain.Incoming) error {
	if len(incoming) == 0 {
		return nil
	}

	sessions := lo.Map(incoming, func(item domain.Incoming, _ int) domain.Session {
		return item.Session
	})

	return s.deps.Tx.WithinTx(ctx, func(ctx context.Context) error {
		saved, err := s.deps.Store.CreateSessions(ctx, sessions)
		if err != nil {
			return fmt.Errorf("create sessions: %w", err)
		}

		idByKey := lo.SliceToMap(saved, func(session domain.Session) (sessionKey, uuid.UUID) {
			return keyOf(session), session.ID
		})

		msgs := make([]domain.Message, len(incoming))
		for i, item := range incoming {
			sessionID, ok := idByKey[keyOf(item.Session)]
			if !ok {
				return fmt.Errorf("missing session id for %s/%s", item.Session.Harness, item.Session.ExternalSessionID)
			}
			msg := item.Message
			msg.SessionID = sessionID
			msgs[i] = msg
		}

		if err := s.deps.Store.CreateMessages(ctx, msgs); err != nil {
			return fmt.Errorf("create messages: %w", err)
		}

		return nil
	})
}
