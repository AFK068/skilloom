package natsclient_test

import (
	"errors"
	"testing"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/AFK068/skilloom/ingest/internal/natsclient"
	"github.com/AFK068/skilloom/ingest/internal/natsclient/mock"
)

func TestEnsureStream(t *testing.T) {
	t.Parallel()

	cfg := jetstream.StreamConfig{
		Name:      "INGEST",
		Subjects:  []string{"ingest.>"},
		Storage:   jetstream.FileStorage,
		Retention: jetstream.WorkQueuePolicy,
	}

	t.Run("ok", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		js := mock.NewMockJetStream(gomock.NewController(t))
		js.EXPECT().CreateOrUpdateStream(t.Context(), cfg).Return(nil, nil)
		c := &natsclient.Client{JS: js}

		// ACT
		err := c.EnsureStream(t.Context())

		// ASSERT
		require.NoError(t, err)
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		wantErr := errors.New("jetstream down")
		js := mock.NewMockJetStream(gomock.NewController(t))
		js.EXPECT().CreateOrUpdateStream(t.Context(), cfg).Return(nil, wantErr)
		c := &natsclient.Client{JS: js}

		// ACT
		err := c.EnsureStream(t.Context())

		// ASSERT
		require.ErrorIs(t, err, wantErr)
	})
}
