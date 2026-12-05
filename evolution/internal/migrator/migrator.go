package migrator

import (
	"context"
	"errors"
	"fmt"
	"io/fs"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/AFK068/skilloom/evolution/db"
	"github.com/AFK068/skilloom/evolution/internal/store/postgres"
)

type Deps struct {
	fx.In

	Postgres *postgres.Client
	LC       fx.Lifecycle
	Log      *zap.Logger
}

type Migrator struct {
	pool *pgxpool.Pool
	fsys fs.FS
	log  *zap.Logger
}

func New(d Deps) (*Migrator, error) {
	fsys, err := fs.Sub(db.Migrations, "migrations")
	if err != nil {
		return nil, fmt.Errorf("open migrations fs: %w", err)
	}

	m := &Migrator{
		pool: d.Postgres.Pool,
		fsys: fsys,
		log:  d.Log.Named("migrator"),
	}

	d.LC.Append(fx.Hook{
		OnStart: m.Up,
	})

	return m, nil
}

func (m *Migrator) Up(ctx context.Context) error {
	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return fmt.Errorf("init session locker: %w", err)
	}

	sqlDB := stdlib.OpenDBFromPool(m.pool)
	defer func() { _ = sqlDB.Close() }()

	provider, err := goose.NewProvider(
		goose.DialectPostgres,
		sqlDB,
		m.fsys,
		goose.WithSessionLocker(locker),
	)
	if errors.Is(err, goose.ErrNoMigrations) {
		m.log.Info("no migrations to apply")
		return nil
	}
	if err != nil {
		return fmt.Errorf("init goose provider: %w", err)
	}

	results, err := provider.Up(ctx)
	if err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}

	riverMigrator, err := rivermigrate.New(riverpgxv5.New(m.pool), nil)
	if err != nil {
		return fmt.Errorf("init river migrator: %w", err)
	}

	riverResults, err := riverMigrator.Migrate(ctx, rivermigrate.DirectionUp, nil)
	if err != nil {
		return fmt.Errorf("apply river migrations: %w", err)
	}

	m.log.Info(
		"migrations applied",
		zap.Int("count", len(results)),
		zap.Int("river_count", len(riverResults.Versions)),
	)
	return nil
}
