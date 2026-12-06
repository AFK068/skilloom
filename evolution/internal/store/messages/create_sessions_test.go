package messages_test

import (
	"github.com/google/uuid"

	"github.com/AFK068/skilloom/evolution/internal/domain/harness"
	"github.com/AFK068/skilloom/evolution/internal/domain/messages"
)

func (s *StoreSuite) TestCreateSessions() {
	base := messages.Session{
		SpaceID:           uuid.New(),
		UserID:            uuid.New(),
		Harness:           harness.Claude,
		ExternalSessionID: "chat-1",
	}

	s.Run("empty", func() {
		// ACT
		got, err := s.store.CreateSessions(s.T().Context(), nil)

		// ASSERT
		s.Require().NoError(err)
		s.Nil(got)
	})

	s.Run("insert and deduplicate batch", func() {
		// ARRANGE
		second := base
		second.Harness = harness.Codex
		second.ExternalSessionID = "chat-2"

		// ACT
		got, err := s.store.CreateSessions(s.T().Context(), []messages.Session{base, base, second})

		// ASSERT
		s.Require().NoError(err)
		s.Require().Len(got, 2)
		s.NotEqual(got[0].ID, got[1].ID)
		s.False(got[0].LastIngestedAt.IsZero())
		s.False(got[1].LastIngestedAt.IsZero())

		wantFirst := base
		wantFirst.ID, wantFirst.LastIngestedAt, wantFirst.CreatedAt = got[0].ID, got[0].LastIngestedAt, got[0].CreatedAt
		wantSecond := second
		wantSecond.ID, wantSecond.LastIngestedAt, wantSecond.CreatedAt = got[1].ID, got[1].LastIngestedAt, got[1].CreatedAt
		s.Equal([]messages.Session{wantFirst, wantSecond}, got)
	})

	s.Run("upsert updates last_ingested_at and preserves id", func() {
		// ARRANGE
		first, err := s.store.CreateSessions(s.T().Context(), []messages.Session{base})
		s.Require().NoError(err)
		s.Require().Len(first, 1)

		// ACT
		got, err := s.store.CreateSessions(s.T().Context(), []messages.Session{base})

		// ASSERT
		s.Require().NoError(err)
		s.Require().Len(got, 1)
		s.Equal(first[0].ID, got[0].ID)
		s.Equal(first[0].CreatedAt, got[0].CreatedAt)
		s.False(got[0].LastIngestedAt.Before(first[0].LastIngestedAt))
	})
}
