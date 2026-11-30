package postgres

import (
	"go.uber.org/fx"

	"github.com/AFK068/skilloom/history/internal/store"
)

var Module = fx.Module(
	"postgres",

	fx.Provide(
		New,
		func(c *Client) store.DB { return c },
	),
	fx.Invoke(
		func(*Client) {},
	),
)
