package main

import (
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"

	"github.com/AFK068/skilloom/history/internal/config"
	"github.com/AFK068/skilloom/history/internal/migrator"
	historystore "github.com/AFK068/skilloom/history/internal/store/history"
	"github.com/AFK068/skilloom/history/internal/store/postgres"
)

func main() {
	fx.New(
		fx.Provide(func() (*zap.Logger, error) { return zap.NewProduction() }),
		fx.WithLogger(func(l *zap.Logger) fxevent.Logger {
			return &fxevent.ZapLogger{Logger: l}
		}),
		config.Module,
		postgres.Module,
		migrator.Module,
		historystore.Module,
	).Run()
}
