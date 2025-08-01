package cache

import (
	"context"
	"encoding/json"
	"errors"
	"go.uber.org/zap"
	"strconv"
	"time"

	"github.com/go-redis/redis/v8"
)

var (
	ctx           = context.Background()
	ErrInLock     = errors.New("操作太频繁，请稍后重试")
	ErrOnceInTime = errors.New("一定时间内只能操作一次，请稍后重试")
)

type Redis struct {
	rdb    *redis.Client
	logger *zap.Logger
}

func NewRedis(addr, pwd string, db int, logger *zap.Logger) Cache {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: pwd,
		DB:       db,
	})

	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		panic(err)
	}

	return &Redis{rdb: rdb, logger: logger}
}

func (s *Redis) GetString(key string) (string, error) {
	return s.rdb.Get(ctx, key).Result()
}

func (s *Redis) GetJSON(key string, reply interface{}) error {
	data, err := s.rdb.Get(ctx, key).Result()
	if err != nil {
		return err
	}
	err = json.Unmarshal([]byte(data), &reply)

	return err
}

func (s *Redis) GetInt(key string) (i int, err error) {
	str, err := s.rdb.Get(ctx, key).Result()
	if err != nil {
		return
	}
	i, err = strconv.Atoi(str)
	return
}

func (s *Redis) SetJSON(key string, val interface{}, timeout int64) error {
	data, err := json.Marshal(val)
	if err != nil {
		return err
	}
	err = s.rdb.SetEX(ctx, key, data, time.Duration(timeout)*time.Second).Err()

	return err
}

func (s *Redis) SetString(key, val string, timeout int64) error {
	return s.rdb.SetEX(ctx, key, val, time.Duration(timeout)*time.Second).Err()
}

func (s *Redis) Set(key string, val interface{}, timeout int64) error {
	return s.rdb.SetEX(ctx, key, val, time.Duration(timeout)*time.Second).Err()
}

func (s *Redis) IsExist(key string) bool {
	a, _ := s.rdb.Exists(ctx, key).Result()

	return a > 0
}

func (s *Redis) Delete(key string) error {
	return s.rdb.Del(ctx, key).Err()
}

func (s *Redis) TTL(key string) (time.Duration, error) {
	return s.rdb.TTL(ctx, key).Result()
}

func (s *Redis) IncrBy(key string, value int64, ttl int64) (int64, error) {
	by, err := s.rdb.IncrBy(ctx, key, value).Result()
	if err != nil {
		return 0, err
	}
	if by == value {
		_, err := s.Expire(key, ttl)
		if err != nil {
			return 0, err
		}
	}

	return by, nil
}

func (s *Redis) HIncrBy(key, field string, incr int64, ttl int64) (int64, error) {
	by, err := s.rdb.HIncrBy(ctx, key, field, incr).Result()
	if err != nil {
		return 0, err
	}
	if by == incr {
		_, err := s.Expire(key, ttl)
		if err != nil {
			return 0, err
		}
	}

	return by, nil
}

func (s *Redis) HGet(key, field string) (string, error) {
	return s.rdb.HGet(ctx, key, field).Result()
}

func (s *Redis) Expire(key string, expiration int64) (bool, error) {
	return s.rdb.Expire(ctx, key, time.Duration(expiration)*time.Second).Result()
}

func (s *Redis) InLock(key string, f func() (interface{}, error), ttl int64) (interface{}, error) {
	by, err := s.IncrBy(key, 1, ttl)
	if err != nil {
		return nil, err
	}

	if by != 1 {
		return nil, ErrInLock
	}

	val, err := f()
	if err != nil {
		if err := s.Delete(key); err != nil {
			s.logger.Sugar().With(map[string]interface{}{
				"key": key,
				"val": val,
			}).Errorf("删除锁缓存错误：%v", err)
		}
		return nil, err
	}

	err = s.Delete(key)
	if err != nil {
		return nil, err
	}

	return val, err
}

// OnceInTime 在ttl秒内只执行一次(等待key自然过期). 注意和 InLock 不同，InLock 一旦执行成功就会删除锁，这里不会！
func (s *Redis) OnceInTime(key string, f func() (interface{}, error), ttl int64) (interface{}, error) {
	by, err := s.IncrBy(key, 1, ttl)
	if err != nil {
		return nil, err
	}

	if by != 1 {
		return nil, ErrOnceInTime
	}

	val, err := f()

	return val, err
}

func (s *Redis) LPush(key string, values ...interface{}) (int64, error) {
	return s.rdb.LPush(ctx, key, values...).Result()
}

func (s *Redis) RPop(key string) (string, error) {
	return s.rdb.RPop(ctx, key).Result()
}
