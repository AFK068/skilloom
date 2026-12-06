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

func TestGenerate(t *testing.T) {
	t.Parallel()

	t.Run("ok", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		llm := mock.NewMockChatCompleter(gomock.NewController(t))
		c := &Client{
			cfg: config.AIConfig{LLM: config.LLMConfig{Model: "gpt-4o"}},
			llm: llm,
		}
		llm.EXPECT().
			New(t.Context(), gomock.Any()).
			Return(&openai.ChatCompletion{
				Choices: []openai.ChatCompletionChoice{
					{Message: openai.ChatCompletionMessage{Content: "hello"}},
				},
				Usage: openai.CompletionUsage{
					PromptTokens:     10,
					CompletionTokens: 5,
					TotalTokens:      15,
				},
			}, nil)

		// ACT
		res, err := c.Generate(t.Context(), domain.GenerateRequest{Prompt: "hi"})

		// ASSERT
		require.NoError(t, err)
		require.Equal(t, domain.GenerateResponse{
			Content: "hello",
			Usage: domain.Usage{
				PromptTokens:     10,
				CompletionTokens: 5,
				TotalTokens:      15,
			},
		}, res)
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		wantErr := errors.New("api down")
		llm := mock.NewMockChatCompleter(gomock.NewController(t))
		c := &Client{
			cfg: config.AIConfig{LLM: config.LLMConfig{Model: "gpt-4o"}},
			llm: llm,
		}
		llm.EXPECT().
			New(t.Context(), gomock.Any()).
			Return(nil, wantErr)

		// ACT
		_, err := c.Generate(t.Context(), domain.GenerateRequest{Prompt: "hi"})

		// ASSERT
		require.ErrorIs(t, err, wantErr)
	})

	t.Run("invalid request", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		llm := mock.NewMockChatCompleter(gomock.NewController(t))
		c := &Client{llm: llm}

		// ACT
		_, err := c.Generate(t.Context(), domain.GenerateRequest{})

		// ASSERT
		require.Error(t, err)
	})
}
