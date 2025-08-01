package job

import (
	"golayout/internal/container"
)

// Job 所有 Job 都放这里, 方便统一调用
type Job struct {
	DemoQueue *DemoQueue
}

func New(c *container.Container) *Job {
	return &Job{
		NewDemoQueue(c),
	}
}
