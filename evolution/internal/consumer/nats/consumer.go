package natscons

import (
	"context"
	"fmt"
	"sync"

	"github.com/nats-io/nats.go/jetstream"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/AFK068/skilloom/evolution/internal/domain/messages"
)

//go:generate go tool mockgen -source=$GOFILE -destination=mock/consumer_mock.go -package=mock
//go:generate go tool mockgen -destination=mock/jetstream_mock.go -package=mock github.com/nats-io/nats.go/jetstream Msg

type Client interface {
	EnsureConsumer(ctx context.Context, cfg jetstream.ConsumerConfig) (jetstream.Consumer, error)
}

type MessagesService interface {
	SaveMessages(ctx context.Context, msgs []messages.Incoming) error
}

type Deps struct {
	fx.In

	Client   Client
	Messages MessagesService
	Log      *zap.Logger
}

type Consumer struct {
	deps   Deps
	log    *zap.Logger
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

func New(d Deps) *Consumer {
	return &Consumer{
		deps: d,
		log:  d.Log.Named("nats consumer"),
	}
}

func (c *Consumer) Start(lc fx.Lifecycle) {
	lc.Append(fx.Hook{
		OnStart: c.onStart,
		OnStop:  c.onStop,
	})
}

func (c *Consumer) onStart(ctx context.Context) error {
	consumer, err := c.deps.Client.EnsureConsumer(ctx, jetstream.ConsumerConfig{
		Durable:       consumerDurable,
		FilterSubject: messagesSubject,
		AckPolicy:     jetstream.AckExplicitPolicy,
	})
	if err != nil {
		return fmt.Errorf("ensure consumer: %w", err)
	}

	runCtx, cancel := context.WithCancel(context.Background())
	c.cancel = cancel

	c.wg.Go(func() { c.run(runCtx, consumer) })
	return nil
}

func (c *Consumer) onStop(context.Context) error {
	c.cancel()
	c.wg.Wait()
	return nil
}
