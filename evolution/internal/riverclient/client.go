package riverclient

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/AFK068/skilloom/evolution/internal/jobs"
	"github.com/AFK068/skilloom/evolution/internal/migrator"
	"github.com/AFK068/skilloom/evolution/internal/store/postgres"
)

const defaultScanInterval = time.Minute

type Deps struct {
	fx.In

	Postgres   *postgres.Client
	Migrator   *migrator.Migrator
	Scan       *jobs.ScanSessionsWorker
	Extract    *jobs.ExtractSessionWorker
	Synthesize *jobs.SynthesizeEpisodeWorker
	Publish    *jobs.PublishSkillEventWorker
	LC         fx.Lifecycle
	Log        *zap.Logger
}

type Client struct {
	River *river.Client[pgx.Tx]
	log   *zap.Logger
}

func New(d Deps) (*Client, error) {
	r, err := river.NewClient(riverpgxv5.New(d.Postgres.Pool), newConfig(d))
	if err != nil {
		return nil, fmt.Errorf("create river client: %w", err)
	}

	c := &Client{
		River: r,
		log:   d.Log.Named("river"),
	}

	d.LC.Append(fx.Hook{
		OnStart: c.start,
		OnStop:  c.stop,
	})

	return c, nil
}

func newConfig(d Deps) *river.Config {
	return &river.Config{
		Workers: registerWorkers(d),
		Queues: map[string]river.QueueConfig{
			river.QueueDefault: {MaxWorkers: 1},
			jobs.QueueExtract:  {MaxWorkers: 2},
			jobs.QueueSynth:    {MaxWorkers: 1},
			jobs.QueuePublish:  {MaxWorkers: 4},
		},
		PeriodicJobs: periodicJobs(),
	}
}

func registerWorkers(d Deps) *river.Workers {
	workers := river.NewWorkers()
	river.AddWorker(workers, d.Scan)
	river.AddWorker(workers, d.Extract)
	river.AddWorker(workers, d.Synthesize)
	river.AddWorker(workers, d.Publish)
	return workers
}

func periodicJobs() []*river.PeriodicJob {
	return []*river.PeriodicJob{
		river.NewPeriodicJob(
			river.PeriodicInterval(defaultScanInterval),
			func() (river.JobArgs, *river.InsertOpts) {
				return jobs.ScanSessionsArgs{}, nil
			},
			&river.PeriodicJobOpts{RunOnStart: true},
		),
	}
}

func (c *Client) start(ctx context.Context) error {
	if err := c.River.Start(ctx); err != nil {
		return fmt.Errorf("start river client: %w", err)
	}

	c.log.Info("started")
	return nil
}

func (c *Client) stop(ctx context.Context) error {
	if err := c.River.Stop(ctx); err != nil {
		return fmt.Errorf("stop river client: %w", err)
	}

	c.log.Info("stopped")
	return nil
}
