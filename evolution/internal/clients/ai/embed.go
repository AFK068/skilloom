package ai

import (
	"context"
	"fmt"

	"github.com/openai/openai-go/v3"
	"github.com/samber/lo"

	domain "github.com/AFK068/skilloom/evolution/internal/domain/ai"
)

func (c *Client) Embed(ctx context.Context, r domain.EmbedRequest) (domain.EmbedResponse, error) {
	if err := r.Validate(); err != nil {
		return domain.EmbedResponse{}, fmt.Errorf("validate embed request: %w", err)
	}

	params := openai.EmbeddingNewParams{
		Model: c.cfg.Embedder.Model,
		Input: openai.EmbeddingNewParamsInputUnion{
			OfArrayOfStrings: r.Texts,
		},
	}
	if d := c.cfg.Embedder.Dimensions; d > 0 {
		params.Dimensions = openai.Int(int64(d))
	}

	res, err := c.emb.New(ctx, params)
	if err != nil {
		return domain.EmbedResponse{}, fmt.Errorf("embed: %w", err)
	}

	if len(res.Data) != len(r.Texts) {
		return domain.EmbedResponse{}, fmt.Errorf("embed: expected %d vectors, got %d", len(r.Texts), len(res.Data))
	}

	vectors := make([][]float32, len(r.Texts))
	for _, item := range res.Data {
		if item.Index < 0 || int(item.Index) >= len(vectors) {
			return domain.EmbedResponse{}, fmt.Errorf("embed: invalid vector index %d", item.Index)
		}
		vectors[item.Index] = lo.Map(item.Embedding, func(v float64, _ int) float32 {
			return float32(v)
		})
	}

	return domain.EmbedResponse{
		Vectors: vectors,
		Usage: domain.Usage{
			PromptTokens: res.Usage.PromptTokens,
			TotalTokens:  res.Usage.TotalTokens,
		},
	}, nil
}
