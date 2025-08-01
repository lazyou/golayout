package tests

import (
	"golayout/internal/job"
	"testing"
)

func newDemoQueue() *job.DemoQueue {
	return job.NewDemoQueue(testDi)
}

// 消费
func TestDemoQueue_Process(t *testing.T) {
	newDemoQueue().Process()
}

// 模拟php数据入队列， 并且消费
func TestDemoQueue_FakerLpushProcess(t *testing.T) {
	err := testLpushDemoQueue()
	if err != nil {
		testDi.Logger.Sugar().Errorf("lpush queue failed.")
		return
	}

	// 单测本身就有执行时间
	newDemoQueue().Process()
}
