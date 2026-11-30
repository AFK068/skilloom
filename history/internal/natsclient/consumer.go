package natsclient

import (
	"context"
	"fmt"

	"github.com/nats-io/nats.go/jetstream"
)

func (c *Client) EnsureConsumer(ctx context.Context, cfg jetstream.ConsumerConfig) (jetstream.Consumer, error) {
	consumer, err := c.JS.CreateOrUpdateConsumer(ctx, streamName, cfg)
	if err != nil {
		return nil, fmt.Errorf("ensure consumer %q on stream %q: %w", cfg.Durable, streamName, err)
	}
	return consumer, nil
}
