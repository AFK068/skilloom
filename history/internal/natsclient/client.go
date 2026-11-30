package natsclient

import (
	"context"
	"fmt"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/AFK068/skilloom/history/internal/config"
)

//go:generate go tool mockgen -source=$GOFILE -destination=mock/jetstream_mock.go -package=mock

const streamName = "INGEST"

type JetStream interface {
	CreateOrUpdateConsumer(
		ctx context.Context,
		stream string,
		cfg jetstream.ConsumerConfig,
	) (jetstream.Consumer, error)
}

type Deps struct {
	fx.In

	Cfg config.Config
	LC  fx.Lifecycle
	Log *zap.Logger
}

type Client struct {
	Deps
	Conn *nats.Conn
	JS   JetStream
	log  *zap.Logger
}

func New(d Deps) (*Client, error) {
	c := &Client{
		Deps: d,
		log:  d.Log.Named("nats"),
	}

	conn, err := nats.Connect(d.Cfg.NATS.URL, c.options()...)
	if err != nil {
		return nil, fmt.Errorf("connect to nats %q: %w", d.Cfg.NATS.URL, err)
	}

	js, err := jetstream.New(conn)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("init jetstream: %w", err)
	}

	c.Conn = conn
	c.JS = js
	c.log.Info("connected", zap.String("url", conn.ConnectedUrl()))

	d.LC.Append(fx.Hook{
		OnStop: c.close,
	})

	return c, nil
}

func (c *Client) options() []nats.Option {
	return []nats.Option{
		nats.Name("skilloom-history"),
		nats.MaxReconnects(-1),
		nats.DisconnectErrHandler(c.onDisconnect),
		nats.ReconnectHandler(c.onReconnect),
	}
}

func (c *Client) onDisconnect(_ *nats.Conn, err error) {
	c.log.Warn("disconnected", zap.Error(err))
}

func (c *Client) onReconnect(conn *nats.Conn) {
	c.log.Info("reconnected", zap.String("url", conn.ConnectedUrl()))
}

func (c *Client) close(context.Context) error {
	if err := c.Conn.Drain(); err != nil {
		return fmt.Errorf("drain nats connection: %w", err)
	}
	return nil
}
