package schedule

import (
	"golayout/internal/container"
	"golayout/internal/job"

	"github.com/spf13/cobra"
)

type Command struct {
	container *container.Container
	cmd       *cobra.Command
	job       *job.Job
}

func NewCommand(c *container.Container, cmd *cobra.Command) *Command {
	return &Command{
		container: c,
		cmd:       cmd,
		job:       job.New(c),
	}
}

func (s *Command) Register() {
	s.cmd.AddCommand(&cobra.Command{
		Use:   "demoQueue",
		Short: "demoQueue",
		Long:  `命令command + 定时cron + 队列queue`,
		Run: func(cmd *cobra.Command, args []string) {
			s.job.DemoQueue.Process(0)
		},
	})
}
