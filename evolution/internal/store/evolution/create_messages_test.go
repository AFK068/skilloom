package evolution_test

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/AFK068/skilloom/evolution/internal/domain/messages"
)

func (s *StoreSuite) TestCreateMessages() {
	sessionID := uuid.New()
	t1 := time.Date(2026, 11, 30, 10, 0, 0, 0, time.Local)
	t2 := t1.Add(time.Minute)

	s.Run("empty", func() {
		// ACT
		err := s.store.CreateMessages(s.T().Context(), nil)

		// ASSERT
		s.Require().NoError(err)
		s.Empty(s.messages())
	})

	s.Run("insert batch", func() {
		// ARRANGE
		input := []messages.Message{
			{
				EventID:    uuid.New(),
				SessionID:  sessionID,
				Role:       "user",
				Text:       "hello",
				Meta:       json.RawMessage(`{"model": "claude"}`),
				CapturedAt: t1,
			},
			{
				EventID:    uuid.New(),
				SessionID:  sessionID,
				Role:       "assistant",
				Text:       "world",
				Meta:       json.RawMessage{},
				CapturedAt: t2,
			},
		}

		// ACT
		err := s.store.CreateMessages(s.T().Context(), input)

		// ASSERT
		s.Require().NoError(err)
		want := append([]messages.Message(nil), input...)
		want[1].Meta = nil
		s.Equal(want, s.messages())
	})

	s.Run("skip duplicate event_id", func() {
		// ARRANGE
		first := messages.Message{
			EventID:    uuid.New(),
			SessionID:  sessionID,
			Role:       "user",
			Text:       "original",
			CapturedAt: t1,
		}
		dup := first
		dup.Text = "modified"
		dup.CapturedAt = t2

		second := messages.Message{
			EventID:    uuid.New(),
			SessionID:  sessionID,
			Role:       "assistant",
			Text:       "second",
			CapturedAt: t2,
		}

		s.Require().NoError(s.store.CreateMessages(s.T().Context(), []messages.Message{first}))

		// ACT
		err := s.store.CreateMessages(s.T().Context(), []messages.Message{dup, second})

		// ASSERT
		s.Require().NoError(err)
		s.Equal([]messages.Message{first, second}, s.messages())
	})
}
