package postgres

import (
	"go.uber.org/fx"

	"github.com/AFK068/skilloom/evolution/internal/store"
)

var Module = fx.Module(
	"postgres",

	fx.Provide(
		New,
		func(c *Client) store.DB { return c },
		func(c *Client) store.TxManager { return c },
	),
	fx.Invoke(
		func(*Client) {},
	),
)
