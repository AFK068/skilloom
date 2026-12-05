package evolution

import (
	"context"
	_ "embed"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/samber/lo"

	"github.com/AFK068/skilloom/evolution/internal/domain/messages"
)

//go:embed query/create_sessions.sql
var createSessionsQuery string

func (s *Store) CreateSessions(ctx context.Context, sessions []messages.Session) ([]messages.Session, error) {
	if len(sessions) == 0 {
		return nil, nil
	}

	rows, err := s.deps.DB.Query(
		ctx,
		createSessionsQuery,
		lo.Map(sessions, func(s messages.Session, _ int) uuid.UUID { return s.SpaceID }),
		lo.Map(sessions, func(s messages.Session, _ int) uuid.UUID { return s.UserID }),
		lo.Map(sessions, func(s messages.Session, _ int) string { return s.Harness.String() }),
		lo.Map(sessions, func(s messages.Session, _ int) string { return s.ExternalSessionID }),
		lo.Map(sessions, func(s messages.Session, _ int) time.Time { return s.FirstMessageAt }),
		lo.Map(sessions, func(s messages.Session, _ int) time.Time { return s.LastMessageAt }),
	)
	if err != nil {
		return nil, fmt.Errorf("create sessions: %w", err)
	}

	result, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (messages.Session, error) {
		var session messages.Session
		err := row.Scan(
			&session.ID,
			&session.SpaceID,
			&session.UserID,
			&session.Harness,
			&session.ExternalSessionID,
			&session.FirstMessageAt,
			&session.LastMessageAt,
			&session.CreatedAt,
		)
		return session, err
	})
	if err != nil {
		return nil, fmt.Errorf("collect sessions: %w", err)
	}

	return result, nil
}
