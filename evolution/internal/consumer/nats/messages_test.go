package natscons_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx/fxtest"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"

	natscons "github.com/AFK068/skilloom/evolution/internal/consumer/nats"
	"github.com/AFK068/skilloom/evolution/internal/consumer/nats/mock"
	"github.com/AFK068/skilloom/evolution/internal/domain/harness"
	"github.com/AFK068/skilloom/evolution/internal/domain/messages"
	"github.com/AFK068/skilloom/evolution/internal/domain/role"
)

func TestHandleBatch(t *testing.T) {
	t.Parallel()

	capturedAt := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	rawPayload := []byte(`{
		"event_id": "33333333-3333-3333-3333-333333333333",
		"user_id": "11111111-1111-1111-1111-111111111111",
		"space_id": "22222222-2222-2222-2222-222222222222",
		"harness": "claude",
		"session_id": "sess-1",
		"role": "user",
		"text": "hello",
		"captured_at": "2026-11-30T12:00:00Z"
	}`)
	want := messages.Incoming{
		Session: messages.Session{
			SpaceID:           uuid.MustParse("22222222-2222-2222-2222-222222222222"),
			UserID:            uuid.MustParse("11111111-1111-1111-1111-111111111111"),
			Harness:           harness.Claude,
			ExternalSessionID: "sess-1",
			FirstMessageAt:    capturedAt,
			LastMessageAt:     capturedAt,
		},
		Message: messages.Message{
			EventID:    uuid.MustParse("33333333-3333-3333-3333-333333333333"),
			Role:       role.User,
			Text:       "hello",
			CapturedAt: capturedAt,
		},
	}

	t.Run("ok", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		ctrl := gomock.NewController(t)
		msg := mock.NewMockMsg(ctrl)
		msg.EXPECT().Data().Return(rawPayload)
		msg.EXPECT().Ack().Return(nil)
		svc := mock.NewMockMessagesService(ctrl)
		svc.EXPECT().SaveMessages(t.Context(), []messages.Incoming{want}).Return(nil)
		c := natscons.New(natscons.Deps{Messages: svc, Log: zap.NewNop()})

		// ACT
		c.HandleBatch(t.Context(), []jetstream.Msg{msg})
	})

	t.Run("empty", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		svc := mock.NewMockMessagesService(gomock.NewController(t))
		c := natscons.New(natscons.Deps{Messages: svc, Log: zap.NewNop()})

		// ACT
		c.HandleBatch(t.Context(), nil)
	})

	t.Run("invalid json", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		ctrl := gomock.NewController(t)
		bad := mock.NewMockMsg(ctrl)
		bad.EXPECT().Data().Return([]byte("{bad"))
		bad.EXPECT().Term().Return(nil)

		good := mock.NewMockMsg(ctrl)
		good.EXPECT().Data().Return(rawPayload)
		good.EXPECT().Ack().Return(nil)

		svc := mock.NewMockMessagesService(ctrl)
		svc.EXPECT().SaveMessages(t.Context(), []messages.Incoming{want}).Return(nil)
		c := natscons.New(natscons.Deps{Messages: svc, Log: zap.NewNop()})

		// ACT
		c.HandleBatch(t.Context(), []jetstream.Msg{bad, good})
	})

	t.Run("invalid payload", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		ctrl := gomock.NewController(t)
		invalid := mock.NewMockMsg(ctrl)
		invalid.EXPECT().Data().Return([]byte("{}"))
		invalid.EXPECT().Term().Return(nil)
		svc := mock.NewMockMessagesService(ctrl)
		c := natscons.New(natscons.Deps{Messages: svc, Log: zap.NewNop()})

		// ACT
		c.HandleBatch(t.Context(), []jetstream.Msg{invalid})
	})

	t.Run("save error", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		ctrl := gomock.NewController(t)
		msg := mock.NewMockMsg(ctrl)
		msg.EXPECT().Data().Return(rawPayload)
		msg.EXPECT().Nak().Return(nil)
		svc := mock.NewMockMessagesService(ctrl)
		svc.EXPECT().SaveMessages(t.Context(), []messages.Incoming{want}).Return(errors.New("db down"))
		c := natscons.New(natscons.Deps{Messages: svc, Log: zap.NewNop()})

		// ACT
		c.HandleBatch(t.Context(), []jetstream.Msg{msg})
	})
}

func TestStartError(t *testing.T) {
	t.Parallel()

	// ARRANGE
	wantErr := errors.New("nats down")
	client := mock.NewMockClient(gomock.NewController(t))
	client.EXPECT().EnsureConsumer(t.Context(), gomock.Any()).Return(nil, wantErr)
	c := natscons.New(natscons.Deps{Client: client, Log: zap.NewNop()})
	lc := fxtest.NewLifecycle(t)
	c.Start(lc)

	// ACT
	err := lc.Start(t.Context())

	// ASSERT
	require.ErrorIs(t, err, wantErr)
}
