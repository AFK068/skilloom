package grpcserver

import "go.uber.org/fx"

var Module = fx.Module(
	"grpc",

	fx.Provide(
		NewHandler,
		New,
	),
	fx.Invoke(
		(*Server).Start,
	),
)
