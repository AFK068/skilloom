package jobs

import (
	"context"

	"github.com/riverqueue/river"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

type SynthesizeEpisodeArgs struct{}

func (SynthesizeEpisodeArgs) Kind() string { return "synthesize_episode" }

func (SynthesizeEpisodeArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{
		Queue: QueueSynth,
	}
}

type SynthesizeEpisodeDeps struct {
	fx.In

	Log *zap.Logger
}

type SynthesizeEpisodeWorker struct {
	river.WorkerDefaults[SynthesizeEpisodeArgs]

	log *zap.Logger
}

func NewSynthesizeEpisodeWorker(d SynthesizeEpisodeDeps) *SynthesizeEpisodeWorker {
	return &SynthesizeEpisodeWorker{
		log: d.Log.Named("synthesize_episode worker"),
	}
}

func (w *SynthesizeEpisodeWorker) Work(_ context.Context, _ *river.Job[SynthesizeEpisodeArgs]) error {
	w.log.Info("synthesize_episode stub")
	return nil
}
