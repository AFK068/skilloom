package natsclient_test

import (
	"errors"
	"testing"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/AFK068/skilloom/evolution/internal/natsclient"
	"github.com/AFK068/skilloom/evolution/internal/natsclient/mock"
)

func TestEnsureConsumer(t *testing.T) {
	t.Parallel()

	cfg := jetstream.ConsumerConfig{
		Durable:       "evolution-messages",
		FilterSubject: "ingest.messages",
		AckPolicy:     jetstream.AckExplicitPolicy,
	}

	t.Run("ok", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		js := mock.NewMockJetStream(gomock.NewController(t))
		js.EXPECT().CreateOrUpdateConsumer(t.Context(), "INGEST", cfg).Return(nil, nil)
		c := &natsclient.Client{JS: js}

		// ACT
		_, err := c.EnsureConsumer(t.Context(), cfg)

		// ASSERT
		require.NoError(t, err)
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		wantErr := errors.New("nats down")
		js := mock.NewMockJetStream(gomock.NewController(t))
		js.EXPECT().CreateOrUpdateConsumer(t.Context(), "INGEST", cfg).Return(nil, wantErr)
		c := &natsclient.Client{JS: js}

		// ACT
		_, err := c.EnsureConsumer(t.Context(), cfg)

		// ASSERT
		require.ErrorIs(t, err, wantErr)
	})
}
