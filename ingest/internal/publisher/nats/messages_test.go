package natspub_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"

	"github.com/AFK068/skilloom/ingest/internal/domain/message"
	"github.com/AFK068/skilloom/ingest/internal/domain/principal"
	natspub "github.com/AFK068/skilloom/ingest/internal/publisher/nats"
	"github.com/AFK068/skilloom/ingest/internal/publisher/nats/mock"
)

func TestPublishMessage(t *testing.T) {
	t.Parallel()

	p := principal.Principal{
		UserID:  uuid.MustParse("11111111-1111-1111-1111-111111111111"),
		SpaceID: uuid.MustParse("22222222-2222-2222-2222-222222222222"),
	}

	const eventID = "33333333-3333-3333-3333-333333333333"
	msg := message.Message{
		EventID:    uuid.MustParse(eventID),
		Harness:    "claude",
		SessionID:  "sess-1",
		Role:       "user",
		Text:       "hello world",
		CapturedAt: time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC),
		Meta:       json.RawMessage(`{"source":"cli"}`),
	}

	t.Run("ok", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		client := mock.NewMockClient(gomock.NewController(t))
		client.EXPECT().
			Publish(t.Context(), "ingest.messages", eventID, gomock.Any()).
			Do(func(_ context.Context, _, _ string, data []byte) {
				assert.JSONEq(t, `{
					"event_id": "33333333-3333-3333-3333-333333333333",
					"user_id": "11111111-1111-1111-1111-111111111111",
					"space_id": "22222222-2222-2222-2222-222222222222",
					"harness": "claude",
					"session_id": "sess-1",
					"role": "user",
					"text": "hello world",
					"captured_at": "2026-11-28T12:00:00Z",
					"meta": {"source": "cli"}
				}`, string(data))
			}).
			Return(nil)
		pub := natspub.New(natspub.Deps{Client: client, Log: zap.NewNop()})

		// ACT
		err := pub.PublishMessage(t.Context(), p, msg)

		// ASSERT
		require.NoError(t, err)
	})

	t.Run("marshal error", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		invalid := msg
		invalid.Meta = json.RawMessage("{")
		client := mock.NewMockClient(gomock.NewController(t))
		pub := natspub.New(natspub.Deps{Client: client, Log: zap.NewNop()})

		// ACT
		err := pub.PublishMessage(t.Context(), p, invalid)

		// ASSERT
		require.Error(t, err)
	})

	t.Run("publish error", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		wantErr := errors.New("nats down")
		client := mock.NewMockClient(gomock.NewController(t))
		client.EXPECT().
			Publish(t.Context(), "ingest.messages", eventID, gomock.Any()).
			Return(wantErr)
		pub := natspub.New(natspub.Deps{Client: client, Log: zap.NewNop()})

		// ACT
		err := pub.PublishMessage(t.Context(), p, msg)

		// ASSERT
		require.ErrorIs(t, err, wantErr)
	})
}
