package jobs

import (
	"context"

	"github.com/riverqueue/river"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

type ExtractSessionArgs struct{}

func (ExtractSessionArgs) Kind() string { return "extract_session" }

func (ExtractSessionArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{
		Queue: QueueExtract,
	}
}

type ExtractSessionDeps struct {
	fx.In

	Log *zap.Logger
}

type ExtractSessionWorker struct {
	river.WorkerDefaults[ExtractSessionArgs]

	log *zap.Logger
}

func NewExtractSessionWorker(d ExtractSessionDeps) *ExtractSessionWorker {
	return &ExtractSessionWorker{
		log: d.Log.Named("extract_session worker"),
	}
}

func (w *ExtractSessionWorker) Work(_ context.Context, _ *river.Job[ExtractSessionArgs]) error {
	w.log.Info("extract_session stub")
	return nil
}
