package natscons

import (
	"go.uber.org/fx"

	"github.com/AFK068/skilloom/history/internal/natsclient"
)

var Module = fx.Module(
	"nats-consumer",

	fx.Provide(
		func(c *natsclient.Client) Client { return c },
		New,
	),
	fx.Invoke(
		(*Consumer).Start,
	),
)
