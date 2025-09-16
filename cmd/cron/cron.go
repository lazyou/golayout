package cron

import (
	"github.com/spf13/cobra"
	"golayout/internal/container"
	"golayout/internal/schedule"
	"os"
	"os/signal"

	"github.com/robfig/cron/v3"
)

type Cron struct {
	container *container.Container
}

func New(c *container.Container) *Cron {
	return &Cron{c}
}

func (s *Cron) Cmd() *cobra.Command {
	return &cobra.Command{
		Use:   "cron",
		Short: "start the cron server",
		Long:  `启动 cron server`,
		Run: func(cmd *cobra.Command, args []string) {
			s.run()
		},
	}
}

func (s *Cron) run() {
	c := cron.New(cron.WithSeconds())
	if err := schedule.New(s.container, c).Register(); err != nil {
		panic(err)
	}

	go c.Start()
	// 开启协程执行定时任务, 然后阻塞代码, 直到监听到 中断信号.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, os.Kill)
	<-quit
}
