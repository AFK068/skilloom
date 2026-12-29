package main

import (
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"

	"github.com/AFK068/skilloom/evolution/internal/clients/ai"
	"github.com/AFK068/skilloom/evolution/internal/clients/skills"
	"github.com/AFK068/skilloom/evolution/internal/config"
	natscons "github.com/AFK068/skilloom/evolution/internal/consumer/nats"
	"github.com/AFK068/skilloom/evolution/internal/jobs"
	"github.com/AFK068/skilloom/evolution/internal/migrator"
	"github.com/AFK068/skilloom/evolution/internal/natsclient"
	"github.com/AFK068/skilloom/evolution/internal/riverclient"
	"github.com/AFK068/skilloom/evolution/internal/services/messages"
	messagesstore "github.com/AFK068/skilloom/evolution/internal/store/messages"
	"github.com/AFK068/skilloom/evolution/internal/store/postgres"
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
		ai.Module,
		skills.Module,
		postgres.Module,
		migrator.Module,
		jobs.Module,
		riverclient.Module,
		natsclient.Module,
		messagesstore.Module,
		messages.Module,
		natscons.Module,
	}
}
