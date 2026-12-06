package ai

import (
	"context"
	"fmt"

	"github.com/samber/lo"

	domain "github.com/AFK068/skilloom/evolution/internal/domain/ai"
)

type rerankRequestDTO struct {
	Model     string   `json:"model"`
	Query     string   `json:"query"`
	Documents []string `json:"documents"`
	TopN      int      `json:"top_n,omitempty"`
}

type rerankItemDTO struct {
	Index          int     `json:"index"`
	RelevanceScore float64 `json:"relevance_score"`
}

type rerankResponseDTO struct {
	Results []rerankItemDTO `json:"results"`
}

func (c *Client) Rerank(ctx context.Context, r domain.RerankRequest) (domain.RerankResponse, error) {
	if err := r.Validate(); err != nil {
		return domain.RerankResponse{}, fmt.Errorf("validate rerank request: %w", err)
	}

	req := rerankRequestDTO{
		Model:     c.cfg.Reranker.Model,
		Query:     r.Query,
		Documents: r.Documents,
		TopN:      r.TopN,
	}

	var dto rerankResponseDTO
	if err := c.rr.Post(ctx, "rerank", req, &dto); err != nil {
		return domain.RerankResponse{}, fmt.Errorf("rerank: %w", err)
	}

	return domain.RerankResponse{
		Results: lo.Map(dto.Results, func(item rerankItemDTO, _ int) domain.RankedDocument {
			return domain.RankedDocument{
				Index: item.Index,
				Score: item.RelevanceScore,
			}
		}),
	}, nil
}
