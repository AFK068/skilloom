package messages

import "go.uber.org/fx"

var Module = fx.Module(
	"messages-store",

	fx.Provide(
		New,
	),
)
