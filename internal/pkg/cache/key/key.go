package key

import "fmt"

const (
	demoQueue     = "demo_queue"
	demoQueueLock = "demo_queue_lock"
)

type Key struct{}

func New() *Key {
	return &Key{}
}

func (s *Key) DemoQueue() string {
	return demoQueue
}

func (s *Key) DemoQueueLock(idx int) string {
	return fmt.Sprintf("%v_%v", demoQueueLock, idx)
}
