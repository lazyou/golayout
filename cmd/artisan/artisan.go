package artisan

import (
	"github.com/spf13/cobra"
	"golayout/internal/container"
	"golayout/internal/schedule"
)

type Artisan struct {
	container *container.Container
}

func New(c *container.Container) *Artisan {
	return &Artisan{c}
}

func (s *Artisan) Cmd() *cobra.Command {
	// 命令嵌套, 在 artisan 底下再注册 子命令!
	cmd := &cobra.Command{
		Use:   "artisan",
		Short: "artisan",
		Long:  `artisan`,
		Run: func(cmd *cobra.Command, args []string) {
		},
	}

	// 定时任务 注册 执行的命令脚本
	schedule.NewCommand(s.container, cmd).Register()

	return cmd
}
