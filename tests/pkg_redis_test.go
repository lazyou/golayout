package tests

import (
	"errors"
	"github.com/go-redis/redis/v8"
	"testing"
)

func TestRedisInLock(t *testing.T) {
	queueRes, queueErr := testDi.Cache.InLock("test_queue_lock", func() (interface{}, error) {
		// 正常业务返回的 error 不影响 lock，会进行下一个队列

		// 模拟队列未考虑的 panic 情况，此次队列会锁住 ttl秒。
		// panic("xxx")

		for {
			popRes, popErr := testDi.Cache.RPop("test_queue_data")
			testPrintNameVal("popRes", popRes)
			testPrintNameVal("popErr", popErr)

			if popErr != nil {
				if errors.Is(popErr, redis.Nil) {
					testDi.Logger.Sugar().Infof("test queue no data:%#v", popRes)
					// 队列没数据是 continue 才对， 这里 break 是为了单测查看效果。
					break
				} else {
					testDi.Logger.Sugar().Errorf("test queue deadly err:%$v", popErr)
					break
				}
			}

			// 模拟闭包出错（panic || error）: 第一次 panic 执行中断， lock key 未被删除； 后续执行， lock 值不断累加，queueErr : &errors.errorString{s:"操作太频繁，请稍后重试"}
			// TIP: 从第一次出错起， ttl 秒内无法执行业务， 所以 ttl 可能要小一点（保证ttl秒内足够完成闭包内的业务）。
			//panic("模拟闭包出错")
		}

		return nil, nil
	}, 60)

	testPrintNameVal("queueRes", queueRes)
	testPrintNameVal("queueErr", queueErr)
}
