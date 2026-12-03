package ai

import (
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/AFK068/skilloom/evolution/internal/config"
)

type Deps struct {
	fx.In

	Cfg config.Config
	Log *zap.Logger
}

type Client struct {
	deps Deps
	log  *zap.Logger
}

func New(d Deps) *Client {
	return &Client{
		deps: d,
		log:  d.Log.Named("ai client"),
	}
}
