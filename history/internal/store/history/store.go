package history

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

type DB interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Begin(ctx context.Context) (pgx.Tx, error)
}

type Deps struct {
	fx.In

	DB  DB
	Log *zap.Logger
}

type Store struct {
	Deps
	log *zap.Logger
}

func New(d Deps) *Store {
	return &Store{
		Deps: d,
		log:  d.Log.Named("history store"),
	}
}
