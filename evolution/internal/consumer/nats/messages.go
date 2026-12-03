package natscons

import (
	"context"
	"encoding/json"
	"time"

	"github.com/nats-io/nats.go/jetstream"
	"go.uber.org/zap"

	"github.com/AFK068/skilloom/evolution/internal/domain/messages"
)

const (
	consumerDurable = "evolution-messages"
	messagesSubject = "ingest.messages"
	batchSize       = 100
	fetchMaxWait    = time.Second
)

func (c *Consumer) run(ctx context.Context, consumer jetstream.Consumer) {
	for ctx.Err() == nil {
		batch, err := consumer.Fetch(batchSize, jetstream.FetchMaxWait(fetchMaxWait))
		if err != nil {
			if ctx.Err() == nil {
				c.log.Error("fetch messages failed", zap.Error(err))
			}
			continue
		}

		var rawMsgs []jetstream.Msg
		for msg := range batch.Messages() {
			rawMsgs = append(rawMsgs, msg)
		}
		if err := batch.Error(); err != nil && ctx.Err() == nil {
			c.log.Error("read message batch failed", zap.Error(err))
		}

		c.HandleBatch(ctx, rawMsgs)
	}
}

func (c *Consumer) HandleBatch(ctx context.Context, rawMsgs []jetstream.Msg) {
	if len(rawMsgs) == 0 {
		return
	}

	var validMsgs []jetstream.Msg
	var incoming []messages.Incoming

	for _, raw := range rawMsgs {
		var payload messagePayload
		if err := json.Unmarshal(raw.Data(), &payload); err != nil {
			c.log.Warn("unmarshal message failed", zap.Error(err))
			if err := raw.Term(); err != nil {
				c.log.Warn("term message failed", zap.Error(err))
			}
			continue
		}

		item := payload.toDomain()
		if err := item.Validate(); err != nil {
			c.log.Warn("invalid message", zap.Error(err))
			if err := raw.Term(); err != nil {
				c.log.Warn("term message failed", zap.Error(err))
			}
			continue
		}

		validMsgs = append(validMsgs, raw)
		incoming = append(incoming, item)
	}

	if len(incoming) == 0 {
		return
	}

	if err := c.deps.Messages.SaveMessages(ctx, incoming); err != nil {
		c.log.Error("save messages failed", zap.Error(err), zap.Int("count", len(incoming)))
		c.reply(validMsgs, jetstream.Msg.Nak, "nak")
		return
	}

	c.reply(validMsgs, jetstream.Msg.Ack, "ack")
}

func (c *Consumer) reply(msgs []jetstream.Msg, fn func(jetstream.Msg) error, op string) {
	for _, m := range msgs {
		if err := fn(m); err != nil {
			c.log.Warn(op+" message failed", zap.Error(err))
		}
	}
}
