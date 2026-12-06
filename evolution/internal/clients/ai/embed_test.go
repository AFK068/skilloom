package ai

import (
	"errors"
	"testing"

	"github.com/openai/openai-go/v3"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/AFK068/skilloom/evolution/internal/clients/ai/mock"
	"github.com/AFK068/skilloom/evolution/internal/config"
	domain "github.com/AFK068/skilloom/evolution/internal/domain/ai"
)

func TestEmbed(t *testing.T) {
	t.Parallel()

	t.Run("ok", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		emb := mock.NewMockEmbedder(gomock.NewController(t))
		c := &Client{
			cfg: config.AIConfig{Embedder: config.EmbedderConfig{Model: "bge-m3"}},
			emb: emb,
		}
		emb.EXPECT().
			New(t.Context(), gomock.Any()).
			Return(&openai.CreateEmbeddingResponse{
				Data: []openai.Embedding{
					{Index: 1, Embedding: []float64{0.3, 0.4}},
					{Index: 0, Embedding: []float64{0.1, 0.2}},
				},
				Usage: openai.CreateEmbeddingResponseUsage{
					PromptTokens: 4,
					TotalTokens:  4,
				},
			}, nil)

		// ACT
		res, err := c.Embed(t.Context(), domain.EmbedRequest{Texts: []string{"first", "second"}})

		// ASSERT
		require.NoError(t, err)
		require.Equal(t, domain.EmbedResponse{
			Vectors: [][]float32{
				{0.1, 0.2},
				{0.3, 0.4},
			},
			Usage: domain.Usage{
				PromptTokens: 4,
				TotalTokens:  4,
			},
		}, res)
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		wantErr := errors.New("api down")
		emb := mock.NewMockEmbedder(gomock.NewController(t))
		c := &Client{
			cfg: config.AIConfig{Embedder: config.EmbedderConfig{Model: "bge-m3"}},
			emb: emb,
		}
		emb.EXPECT().
			New(t.Context(), gomock.Any()).
			Return(nil, wantErr)

		// ACT
		_, err := c.Embed(t.Context(), domain.EmbedRequest{Texts: []string{"first"}})

		// ASSERT
		require.ErrorIs(t, err, wantErr)
	})

	t.Run("invalid request", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		emb := mock.NewMockEmbedder(gomock.NewController(t))
		c := &Client{emb: emb}

		// ACT
		_, err := c.Embed(t.Context(), domain.EmbedRequest{})

		// ASSERT
		require.Error(t, err)
	})
}
