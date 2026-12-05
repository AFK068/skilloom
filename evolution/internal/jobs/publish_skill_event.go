package jobs

import (
	"context"

	"github.com/riverqueue/river"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

type PublishSkillEventArgs struct{}

func (PublishSkillEventArgs) Kind() string { return "publish_skill_event" }

func (PublishSkillEventArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{
		Queue: QueuePublish,
	}
}

type PublishSkillEventDeps struct {
	fx.In

	Log *zap.Logger
}

type PublishSkillEventWorker struct {
	river.WorkerDefaults[PublishSkillEventArgs]

	log *zap.Logger
}

func NewPublishSkillEventWorker(d PublishSkillEventDeps) *PublishSkillEventWorker {
	return &PublishSkillEventWorker{
		log: d.Log.Named("publish_skill_event worker"),
	}
}

func (w *PublishSkillEventWorker) Work(_ context.Context, a *river.Job[PublishSkillEventArgs]) error {
	w.log.Info("publish_skill_event stub")
	return nil
}
