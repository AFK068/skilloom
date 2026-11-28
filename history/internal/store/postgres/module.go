package postgres

import "go.uber.org/fx"

var Module = fx.Module(
	"postgres",

	fx.Provide(
		New,
	),
	fx.Invoke(
		func(*Client) {},
	),
)
