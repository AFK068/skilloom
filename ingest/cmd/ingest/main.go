package main

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"

	"github.com/AFK068/skilloom/ingest/internal/config"
	"github.com/AFK068/skilloom/ingest/internal/natsclient"
	natspub "github.com/AFK068/skilloom/ingest/internal/publisher/nats"
	"github.com/AFK068/skilloom/ingest/internal/services/auth"
	"github.com/AFK068/skilloom/ingest/internal/services/messages"
	"github.com/AFK068/skilloom/ingest/internal/store/redis"
	httpserver "github.com/AFK068/skilloom/ingest/internal/transport/http"
	"github.com/AFK068/skilloom/ingest/internal/transport/http/middleware"
	v1 "github.com/AFK068/skilloom/ingest/internal/transport/http/v1"
)

func main() {
	gin.SetMode(gin.ReleaseMode)

	fx.New(appOptions()...).Run()
}

func appOptions() []fx.Option {
	return []fx.Option{
		fx.Provide(func() (*zap.Logger, error) { return zap.NewProduction() }),
		fx.WithLogger(func(l *zap.Logger) fxevent.Logger {
			return &fxevent.ZapLogger{Logger: l}
		}),
		config.Module,
		natsclient.Module,
		redis.Module,
		natspub.Module,
		auth.Module,
		messages.Module,
		middleware.Module,
		v1.Module,
		httpserver.Module,
	}
}
