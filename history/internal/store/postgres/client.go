package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/AFK068/skilloom/history/internal/config"
)

type Deps struct {
	fx.In

	Cfg config.Config
	LC  fx.Lifecycle
	Log *zap.Logger
}

type Client struct {
	Deps

	Pool *pgxpool.Pool
	log  *zap.Logger
}

func New(d Deps) (*Client, error) {
	cfg, err := pgxpool.ParseConfig(d.Cfg.Postgres.DSN)
	if err != nil {
		return nil, fmt.Errorf("parse postgres dsn: %w", err)
	}

	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		return nil, fmt.Errorf("create postgres pool: %w", err)
	}

	c := &Client{
		Deps: d,
		Pool: pool,
		log:  d.Log.Named("postgres"),
	}

	d.LC.Append(fx.Hook{
		OnStart: c.ping,
		OnStop:  c.close,
	})

	return c, nil
}

func (c *Client) ping(ctx context.Context) error {
	if err := c.Pool.Ping(ctx); err != nil {
		return fmt.Errorf("ping postgres: %w", err)
	}

	c.log.Info("connected")
	return nil
}

func (c *Client) close(context.Context) error {
	c.Pool.Close()
	return nil
}
