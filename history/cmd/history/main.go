package main

import (
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"

	"github.com/AFK068/skilloom/history/internal/config"
	natscons "github.com/AFK068/skilloom/history/internal/consumer/nats"
	"github.com/AFK068/skilloom/history/internal/migrator"
	"github.com/AFK068/skilloom/history/internal/natsclient"
	"github.com/AFK068/skilloom/history/internal/services/messages"
	historystore "github.com/AFK068/skilloom/history/internal/store/history"
	"github.com/AFK068/skilloom/history/internal/store/postgres"
)

func main() {
	fx.New(appOptions()...).Run()
}

func appOptions() []fx.Option {
	return []fx.Option{
		fx.Provide(func() (*zap.Logger, error) { return zap.NewProduction() }),
		fx.WithLogger(func(l *zap.Logger) fxevent.Logger {
			return &fxevent.ZapLogger{Logger: l}
		}),
		config.Module,
		postgres.Module,
		migrator.Module,
		natsclient.Module,
		historystore.Module,
		messages.Module,
		natscons.Module,
	}
}
