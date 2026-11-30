package history

import "go.uber.org/fx"

var Module = fx.Module(
	"history-store",

	fx.Provide(
		New,
	),
)
