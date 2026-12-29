package skills

import "go.uber.org/fx"

var Module = fx.Module(
	"skills",

	fx.Provide(
		New,
	),
)
