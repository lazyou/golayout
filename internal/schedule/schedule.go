package schedule

import (
	"golayout/internal/container"
	"golayout/internal/job"

	"github.com/robfig/cron/v3"
)

type Schedule struct {
	container *container.Container
	cron      *cron.Cron
	job       *job.Job
}

func New(c *container.Container, cron *cron.Cron) *Schedule {
	return &Schedule{
		container: c,
		cron:      cron,
		job:       job.New(c),
	}
}

func (s *Schedule) Register() error {
	if _, err := s.cron.AddFunc("* * * * * *", s.job.DemoQueue.Process); err != nil {
		s.container.Logger.Sugar().Errorf("demo queue cron err:%v", err)
	}

	return nil
}
