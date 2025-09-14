package job

import (
	"encoding/json"
	"errors"
	"github.com/go-redis/redis/v8"
	"golayout/internal/business"
	"golayout/internal/container"
	"time"
)

type (
	DemoQueue struct {
		di           *container.Container
		baseBusiness *business.BaseBusiness
		idx          int
	}

	DemoQueueStruct struct {
		UserId int64  `json:"user_id"`
		Name   string `json:"name"`
		Age    int    `json:"age"`
	}
)

func NewDemoQueue(c *container.Container) *DemoQueue {
	return &DemoQueue{
		di:           c,
		baseBusiness: business.NewBaseBusiness(c),
	}
}

func (s *DemoQueue) Process(idx int) {
	s.idx = idx
	lockKey := s.di.CacheKey.DemoQueueLock(s.idx)

	// s.di.Logger.Sugar().Infof("DemoQueue Process(%v)", idx)
	_, err := s.di.Cache.InLock(lockKey, func() (interface{}, error) {
		// 注意这里是循环从队列消费，所以虽然每秒触发一次队列，不但表每秒才消费一条数据！
		// 只要业务处理够快、消费就够块。【缺点】是终究只能一个队列，如果业务比较啰嗦，就没办法多队列
		// try/multi-schdule-data-race 分支尝试多个队列并发，但 go run --race cmd/main.go cron 发现了数据竞争问题【WARNING: DATA RACE】
		// 【分析】因为自定义的定时任务多开，不像web那样 net/http【为每个 HTTP 请求启动一个独立的 goroutine】, 导致 DemoQueue.Process 只有一个实例却被【并发】调用！
		for {
			pop, err := s.di.Cache.RPop(s.di.CacheKey.DemoQueue())
			if err != nil {
				if !errors.Is(err, redis.Nil) {
					s.di.Logger.Sugar().Errorf("DemoQueue Read Queue Err=%v", err)
					continue
				}
				break
			}

			demo := &DemoQueueStruct{}
			err = json.Unmarshal([]byte(pop), demo)
			if err != nil {
				s.di.Logger.Sugar().With(pop).Errorf("DemoQueue Unmarshal Err=%v", err)
				continue
			}

			s.di.Logger.Sugar().Infof("userId =%v, LockKey=%v, Idx=%v", demo.UserId, lockKey, s.idx)
			time.Sleep(time.Second * 10)
			// s.baseBusiness.IsAdult(demo.Age)
			// s.baseBusiness.DemoBusiness.GetName(demo.Name)
		}
		return nil, nil
	}, 10)

	if err != nil {
		s.di.Logger.Sugar().Errorf("DemoQueue Func LockKey=%v Err=%v", lockKey, err)
		return
	}
}
