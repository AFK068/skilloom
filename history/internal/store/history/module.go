package history

import (
	"go.uber.org/fx"

	"github.com/AFK068/skilloom/history/internal/store/postgres"
)

var Module = fx.Module(
	"history-store",

	fx.Provide(
		func(c *postgres.Client) DB { return c },
		New,
	),
)
