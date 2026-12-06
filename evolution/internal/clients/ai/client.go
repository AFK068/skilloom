package ai

import (
	"context"
	"time"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/AFK068/skilloom/evolution/internal/config"
)

//go:generate go tool mockgen -source=$GOFILE -destination=mock/client_mock.go -package=mock

const defaultMaxRetries = 2

type ChatCompleter interface {
	New(ctx context.Context, body openai.ChatCompletionNewParams, opts ...option.RequestOption) (*openai.ChatCompletion, error)
}

type Embedder interface {
	New(ctx context.Context, body openai.EmbeddingNewParams, opts ...option.RequestOption) (*openai.CreateEmbeddingResponse, error)
}

type Poster interface {
	Post(ctx context.Context, path string, params any, res any, opts ...option.RequestOption) error
}

type Deps struct {
	fx.In

	Cfg config.Config
	Log *zap.Logger
}

type Client struct {
	cfg config.AIConfig
	llm ChatCompleter
	emb Embedder
	rr  Poster
	log *zap.Logger
}

func New(d Deps) *Client {
	c := d.Cfg.AI
	llmClient := newOpenAIClient(c.LLM.BaseURL, c.LLM.APIKey, c.LLM.Timeout)
	embClient := newOpenAIClient(c.Embedder.BaseURL, c.Embedder.APIKey, c.Embedder.Timeout)
	rrClient := newOpenAIClient(c.Reranker.BaseURL, c.Reranker.APIKey, c.Reranker.Timeout)

	return &Client{
		cfg: c,
		llm: &llmClient.Chat.Completions,
		emb: &embClient.Embeddings,
		rr:  &rrClient,
		log: d.Log.Named("ai client"),
	}
}

func newOpenAIClient(baseURL, apiKey string, timeout time.Duration) openai.Client {
	return openai.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey(apiKey),
		option.WithRequestTimeout(timeout),
		option.WithMaxRetries(defaultMaxRetries),
	)
}
