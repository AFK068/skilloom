package natscons

import (
	"go.uber.org/fx"

	"github.com/AFK068/skilloom/evolution/internal/natsclient"
	"github.com/AFK068/skilloom/evolution/internal/services/messages"
)

var Module = fx.Module(
	"nats-consumer",

	fx.Provide(
		func(c *natsclient.Client) Client { return c },
		func(s *messages.Service) MessagesService { return s },
		New,
	),
	fx.Invoke(
		(*Consumer).Start,
	),
)
