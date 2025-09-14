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
	s.RegisterDemoQueue()
	return nil
}

func (s *Schedule) RegisterDemoQueue() {
	num := s.container.Config.Schedule.DemoQueueNum
	for i := 1; i <= num; i++ {
		idx := i
		if _, err := s.cron.AddFunc("* * * * * *", func() { s.job.DemoQueue.Process(idx) }); err != nil {
			s.container.Logger.Sugar().Errorf("demo queue cron err(%v):%v", idx, err)
		}

		s.container.Logger.Sugar().Infof("RegisterDemoQueue 队列第(%v)个队列【注册】", idx)
	}
}
