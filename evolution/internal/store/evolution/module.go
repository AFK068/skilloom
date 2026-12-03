package evolution

import "go.uber.org/fx"

var Module = fx.Module(
	"evolution-store",

	fx.Provide(
		New,
	),
)
