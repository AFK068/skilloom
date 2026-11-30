package history

import (
	"context"
	_ "embed"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/AFK068/skilloom/history/internal/domain/messages"
)

//go:embed query/create_sessions.sql
var createSessionsQuery string

func (s *Store) CreateSessions(ctx context.Context, sessions []messages.Session) ([]messages.Session, error) {
	if len(sessions) == 0 {
		return nil, nil
	}

	spaceIDs := make([]uuid.UUID, len(sessions))
	userIDs := make([]uuid.UUID, len(sessions))
	harnesses := make([]string, len(sessions))
	externalSessionIDs := make([]string, len(sessions))
	firstMessageAts := make([]time.Time, len(sessions))
	lastMessageAts := make([]time.Time, len(sessions))

	for i, session := range sessions {
		spaceIDs[i] = session.SpaceID
		userIDs[i] = session.UserID
		harnesses[i] = session.Harness
		externalSessionIDs[i] = session.ExternalSessionID
		firstMessageAts[i] = session.FirstMessageAt
		lastMessageAts[i] = session.LastMessageAt
	}

	rows, err := s.DB.Query(
		ctx,
		createSessionsQuery,
		spaceIDs,
		userIDs,
		harnesses,
		externalSessionIDs,
		firstMessageAts,
		lastMessageAts,
	)
	if err != nil {
		return nil, fmt.Errorf("create sessions: %w", err)
	}
	defer rows.Close()

	var result []messages.Session
	for rows.Next() {
		var session messages.Session
		if err := rows.Scan(
			&session.ID,
			&session.SpaceID,
			&session.UserID,
			&session.Harness,
			&session.ExternalSessionID,
			&session.FirstMessageAt,
			&session.LastMessageAt,
			&session.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan session: %w", err)
		}
		result = append(result, session)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate sessions: %w", err)
	}

	return result, nil
}
