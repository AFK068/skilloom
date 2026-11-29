package migrator

import "go.uber.org/fx"

var Module = fx.Module(
	"migrator",

	fx.Provide(
		New,
	),
	fx.Invoke(
		func(*Migrator) {},
	),
)
