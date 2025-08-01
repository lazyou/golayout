package key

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

func (s *Key) DemoQueueLock() string {
	return demoQueueLock
}
