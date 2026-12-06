package ai

import (
	"context"
	"fmt"

	"github.com/openai/openai-go/v3"
	"github.com/samber/lo"

	domain "github.com/AFK068/skilloom/evolution/internal/domain/ai"
)

func (c *Client) Generate(ctx context.Context, g domain.GenerateRequest) (domain.GenerateResponse, error) {
	if err := g.Validate(); err != nil {
		return domain.GenerateResponse{}, fmt.Errorf("validate generate request: %w", err)
	}

	params := openai.ChatCompletionNewParams{
		Model: c.cfg.LLM.Model,
		Messages: lo.Ternary(
			g.System != "",
			[]openai.ChatCompletionMessageParamUnion{openai.SystemMessage(g.System), openai.UserMessage(g.Prompt)},
			[]openai.ChatCompletionMessageParamUnion{openai.UserMessage(g.Prompt)},
		),
	}

	if g.Schema != nil {
		switch c.cfg.LLM.JSONMode {
		case "schema", "auto":
			js := openai.ResponseFormatJSONSchemaJSONSchemaParam{
				Name:   g.Schema.Name,
				Schema: g.Schema.Schema,
				Strict: openai.Bool(true),
			}
			if g.Schema.Description != "" {
				js.Description = openai.String(g.Schema.Description)
			}
			params.ResponseFormat.OfJSONSchema = &openai.ResponseFormatJSONSchemaParam{
				JSONSchema: js,
			}
		case "object":
			params.ResponseFormat.OfJSONObject = &openai.ResponseFormatJSONObjectParam{}
		}
	}

	res, err := c.llm.New(ctx, params)
	if err != nil {
		return domain.GenerateResponse{}, fmt.Errorf("generate: %w", err)
	}

	if len(res.Choices) == 0 {
		return domain.GenerateResponse{}, fmt.Errorf("generate: empty choices")
	}

	return domain.GenerateResponse{
		Content: res.Choices[0].Message.Content,
		Usage: domain.Usage{
			PromptTokens:     res.Usage.PromptTokens,
			CompletionTokens: res.Usage.CompletionTokens,
			TotalTokens:      res.Usage.TotalTokens,
		},
	}, nil
}
