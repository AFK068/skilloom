package jobs

import (
	"context"

	"github.com/riverqueue/river"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

type ScanSessionsArgs struct{}

func (ScanSessionsArgs) Kind() string { return "scan_sessions" }

type ScanSessionsDeps struct {
	fx.In

	Log *zap.Logger
}

type ScanSessionsWorker struct {
	river.WorkerDefaults[ScanSessionsArgs]

	log *zap.Logger
}

func NewScanSessionsWorker(d ScanSessionsDeps) *ScanSessionsWorker {
	return &ScanSessionsWorker{
		log: d.Log.Named("scan_sessions worker"),
	}
}

func (w *ScanSessionsWorker) Work(_ context.Context, _ *river.Job[ScanSessionsArgs]) error {
	w.log.Info("scan_sessions stub")
	return nil
}
