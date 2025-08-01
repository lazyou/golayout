package job

import (
	"encoding/json"
	"errors"
	"github.com/go-redis/redis/v8"
	"golayout/internal/business"
	"golayout/internal/container"
)

type (
	DemoQueue struct {
		di           *container.Container
		baseBusiness *business.BaseBusiness
	}

	DemoQueueStruct struct {
		UserId int64  `json:"user_id"`
		Name   string `json:"name"`
		Age    int    `json:"age"`
	}
)

func NewDemoQueue(c *container.Container) *DemoQueue {
	return &DemoQueue{c, business.NewBaseBusiness(c)}
}

func (s *DemoQueue) Process() {
	s.di.Logger.Sugar().Info("DemoQueue Process()")

	_, err := s.di.Cache.InLock(s.di.CacheKey.DemoQueueLock(), func() (interface{}, error) {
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

			s.baseBusiness.IsAdult(demo.Age)
			s.baseBusiness.DemoBusiness.GetName(demo.Name)
		}
		return nil, nil
	}, 60)

	if err != nil {
		s.di.Logger.Sugar().Errorf("DemoQueue Func Err=%v", err)
		return
	}
}
