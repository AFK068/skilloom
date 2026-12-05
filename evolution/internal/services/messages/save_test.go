package messages_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"

	"github.com/AFK068/skilloom/evolution/internal/domain/harness"
	domain "github.com/AFK068/skilloom/evolution/internal/domain/messages"
	"github.com/AFK068/skilloom/evolution/internal/domain/role"
	"github.com/AFK068/skilloom/evolution/internal/services/messages"
	"github.com/AFK068/skilloom/evolution/internal/services/messages/mock"
)

func expectTx(tx *mock.MockTxManager) {
	tx.EXPECT().
		WithinTx(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		})
}

func TestSaveMessages(t *testing.T) {
	t.Parallel()

	t1 := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	sessionID := uuid.MustParse("99999999-9999-9999-9999-999999999999")

	sess := domain.Session{
		SpaceID:           uuid.MustParse("11111111-1111-1111-1111-111111111111"),
		UserID:            uuid.MustParse("22222222-2222-2222-2222-222222222222"),
		Harness:           harness.Claude,
		ExternalSessionID: "chat-1",
		FirstMessageAt:    t1,
		LastMessageAt:     t1,
	}
	msg1 := domain.Message{
		EventID:    uuid.MustParse("33333333-3333-3333-3333-333333333333"),
		Role:       role.User,
		Text:       "hello",
		CapturedAt: t1,
	}
	msg2 := domain.Message{
		EventID:    uuid.MustParse("44444444-4444-4444-4444-444444444444"),
		Role:       role.Assistant,
		Text:       "hi",
		CapturedAt: t1.Add(time.Second),
	}
	incoming := []domain.Incoming{
		{Session: sess, Message: msg1},
		{Session: sess, Message: msg2},
	}

	savedSess := sess
	savedSess.ID = sessionID

	wantMsg1, wantMsg2 := msg1, msg2
	wantMsg1.SessionID = sessionID
	wantMsg2.SessionID = sessionID

	t.Run("empty", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		ctrl := gomock.NewController(t)
		svc := messages.New(messages.Deps{
			Store: mock.NewMockStore(ctrl),
			Tx:    mock.NewMockTxManager(ctrl),
			Log:   zap.NewNop(),
		})

		// ACT
		err := svc.SaveMessages(t.Context(), nil)

		// ASSERT
		require.NoError(t, err)
	})

	t.Run("ok", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		ctrl := gomock.NewController(t)
		st := mock.NewMockStore(ctrl)
		tx := mock.NewMockTxManager(ctrl)
		expectTx(tx)
		gomock.InOrder(
			st.EXPECT().
				CreateSessions(t.Context(), []domain.Session{sess, sess}).
				Return([]domain.Session{savedSess}, nil),
			st.EXPECT().CreateMessages(t.Context(), []domain.Message{wantMsg1, wantMsg2}).Return(nil),
		)
		svc := messages.New(messages.Deps{Store: st, Tx: tx, Log: zap.NewNop()})

		// ACT
		err := svc.SaveMessages(t.Context(), incoming)

		// ASSERT
		require.NoError(t, err)
	})

	t.Run("tx error", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		wantErr := errors.New("tx failed")
		ctrl := gomock.NewController(t)
		tx := mock.NewMockTxManager(ctrl)
		tx.EXPECT().WithinTx(t.Context(), gomock.Any()).Return(wantErr)
		svc := messages.New(messages.Deps{
			Store: mock.NewMockStore(ctrl),
			Tx:    tx,
			Log:   zap.NewNop(),
		})

		// ACT
		err := svc.SaveMessages(t.Context(), incoming)

		// ASSERT
		require.ErrorIs(t, err, wantErr)
	})

	t.Run("create sessions error", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		wantErr := errors.New("db down")
		ctrl := gomock.NewController(t)
		st := mock.NewMockStore(ctrl)
		tx := mock.NewMockTxManager(ctrl)
		expectTx(tx)
		st.EXPECT().CreateSessions(t.Context(), []domain.Session{sess, sess}).Return(nil, wantErr)
		svc := messages.New(messages.Deps{Store: st, Tx: tx, Log: zap.NewNop()})

		// ACT
		err := svc.SaveMessages(t.Context(), incoming)

		// ASSERT
		require.ErrorIs(t, err, wantErr)
	})

	t.Run("missing session id", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		ctrl := gomock.NewController(t)
		st := mock.NewMockStore(ctrl)
		tx := mock.NewMockTxManager(ctrl)
		expectTx(tx)
		st.EXPECT().CreateSessions(t.Context(), []domain.Session{sess, sess}).Return(nil, nil)
		svc := messages.New(messages.Deps{Store: st, Tx: tx, Log: zap.NewNop()})

		// ACT
		err := svc.SaveMessages(t.Context(), incoming)

		// ASSERT
		require.Error(t, err)
	})

	t.Run("create messages error", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		wantErr := errors.New("insert failed")
		ctrl := gomock.NewController(t)
		st := mock.NewMockStore(ctrl)
		tx := mock.NewMockTxManager(ctrl)
		expectTx(tx)
		gomock.InOrder(
			st.EXPECT().
				CreateSessions(t.Context(), []domain.Session{sess, sess}).
				Return([]domain.Session{savedSess}, nil),
			st.EXPECT().CreateMessages(t.Context(), []domain.Message{wantMsg1, wantMsg2}).Return(wantErr),
		)
		svc := messages.New(messages.Deps{Store: st, Tx: tx, Log: zap.NewNop()})

		// ACT
		err := svc.SaveMessages(t.Context(), incoming)

		// ASSERT
		require.ErrorIs(t, err, wantErr)
	})
}
