package evolution_test

import (
	"time"

	"github.com/google/uuid"

	"github.com/AFK068/skilloom/evolution/internal/domain/harness"
	"github.com/AFK068/skilloom/evolution/internal/domain/messages"
)

func (s *StoreSuite) TestCreateSessions() {
	t1 := time.Date(2026, 11, 30, 10, 0, 0, 0, time.Local)
	t2 := t1.Add(time.Hour)
	t3 := t2.Add(time.Hour)

	base := messages.Session{
		SpaceID:           uuid.New(),
		UserID:            uuid.New(),
		Harness:           harness.Claude,
		ExternalSessionID: "chat-1",
		FirstMessageAt:    t2,
		LastMessageAt:     t2,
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
		dup := base
		dup.FirstMessageAt = t1
		dup.LastMessageAt = t3

		second := base
		second.Harness = harness.Codex
		second.ExternalSessionID = "chat-2"

		// ACT
		got, err := s.store.CreateSessions(s.T().Context(), []messages.Session{base, dup, second})

		// ASSERT
		s.Require().NoError(err)
		s.Require().Len(got, 2)
		s.NotEqual(got[0].ID, got[1].ID)

		dup.ID, dup.CreatedAt = got[0].ID, got[0].CreatedAt
		second.ID, second.CreatedAt = got[1].ID, got[1].CreatedAt
		s.Equal([]messages.Session{dup, second}, got)
	})

	s.Run("upsert updates timestamps and preserves id", func() {
		// ARRANGE
		first, err := s.store.CreateSessions(s.T().Context(), []messages.Session{base})
		s.Require().NoError(err)
		s.Require().Len(first, 1)

		update := base
		update.FirstMessageAt = t1
		update.LastMessageAt = t3

		// ACT
		got, err := s.store.CreateSessions(s.T().Context(), []messages.Session{update})

		// ASSERT
		s.Require().NoError(err)
		want := update
		want.ID, want.CreatedAt = first[0].ID, first[0].CreatedAt
		s.Equal([]messages.Session{want}, got)
	})
}
