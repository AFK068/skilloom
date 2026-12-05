package jobs

import "go.uber.org/fx"

var Module = fx.Module(
	"jobs",

	fx.Provide(
		NewScanSessionsWorker,
		NewExtractSessionWorker,
		NewSynthesizeEpisodeWorker,
		NewPublishSkillEventWorker,
	),
)
