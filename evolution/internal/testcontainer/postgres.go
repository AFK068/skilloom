package testcontainer

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/AFK068/skilloom/evolution/internal/migrator"
	"github.com/AFK068/skilloom/evolution/internal/store/postgres"
)

type Postgres struct {
	Client *postgres.Client
	close  func(context.Context) error
}

func StartPostgres(ctx context.Context) (*Postgres, error) {
	ctr, err := tcpostgres.Run(
		ctx,
		"paradedb/paradedb:latest-pg17",
		tcpostgres.WithDatabase("evolution"),
		tcpostgres.WithUsername("postgres"),
		tcpostgres.WithPassword("postgres"),
		tcpostgres.BasicWaitStrategies(),
	)
	if err != nil {
		return nil, fmt.Errorf("start postgres container: %w", err)
	}

	dsn, err := ctr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return nil, errors.Join(fmt.Errorf("postgres connection string: %w", err), ctr.Terminate(ctx))
	}

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("create pgx pool: %w", err), ctr.Terminate(ctx))
	}

	client := &postgres.Client{Pool: pool}
	closeFn := func(ctx context.Context) error {
		pool.Close()
		return ctr.Terminate(ctx)
	}

	m, err := migrator.New(migrator.Deps{
		Postgres: client,
		LC:       nopLifecycle{},
		Log:      zap.NewNop(),
	})
	if err != nil {
		return nil, errors.Join(fmt.Errorf("init migrator: %w", err), closeFn(ctx))
	}
	if err := m.Up(ctx); err != nil {
		return nil, errors.Join(fmt.Errorf("run migrations: %w", err), closeFn(ctx))
	}

	return &Postgres{
		Client: client,
		close:  closeFn,
	}, nil
}

func (p *Postgres) Close(ctx context.Context) error {
	return p.close(ctx)
}

func (p *Postgres) Truncate(ctx context.Context, tables ...string) error {
	if len(tables) == 0 {
		return nil
	}
	_, err := p.Client.Exec(ctx, "TRUNCATE "+strings.Join(tables, ", "))
	return err
}

type nopLifecycle struct{}

func (nopLifecycle) Append(fx.Hook) {}
