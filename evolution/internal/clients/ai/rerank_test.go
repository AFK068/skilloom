package ai

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/openai/openai-go/v3/option"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/AFK068/skilloom/evolution/internal/clients/ai/mock"
	"github.com/AFK068/skilloom/evolution/internal/config"
	domain "github.com/AFK068/skilloom/evolution/internal/domain/ai"
)

func TestRerank(t *testing.T) {
	t.Parallel()

	t.Run("ok", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		rr := mock.NewMockPoster(gomock.NewController(t))
		c := &Client{
			cfg: config.AIConfig{Reranker: config.RerankerConfig{Model: "bge-reranker-v2-m3"}},
			rr:  rr,
		}
		rr.EXPECT().
			Post(t.Context(), "rerank", gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ context.Context, _ string, _ any, res any, _ ...option.RequestOption) error {
				return json.Unmarshal([]byte(`{"results":[{"index":1,"relevance_score":0.9},{"index":0,"relevance_score":0.2}]}`), res)
			})

		// ACT
		res, err := c.Rerank(t.Context(), domain.RerankRequest{
			Query:     "q",
			Documents: []string{"doc0", "doc1"},
			TopN:      2,
		})

		// ASSERT
		require.NoError(t, err)
		require.Equal(t, domain.RerankResponse{
			Results: []domain.RankedDocument{
				{Index: 1, Score: 0.9},
				{Index: 0, Score: 0.2},
			},
		}, res)
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		wantErr := errors.New("api down")
		rr := mock.NewMockPoster(gomock.NewController(t))
		c := &Client{
			cfg: config.AIConfig{Reranker: config.RerankerConfig{Model: "bge-reranker-v2-m3"}},
			rr:  rr,
		}
		rr.EXPECT().
			Post(t.Context(), "rerank", gomock.Any(), gomock.Any()).
			Return(wantErr)

		// ACT
		_, err := c.Rerank(t.Context(), domain.RerankRequest{
			Query:     "q",
			Documents: []string{"doc0"},
		})

		// ASSERT
		require.ErrorIs(t, err, wantErr)
	})

	t.Run("invalid request", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		rr := mock.NewMockPoster(gomock.NewController(t))
		c := &Client{rr: rr}

		// ACT
		_, err := c.Rerank(t.Context(), domain.RerankRequest{})

		// ASSERT
		require.Error(t, err)
	})
}
