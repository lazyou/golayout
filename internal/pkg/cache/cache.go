package cache

import "time"

type Cache interface {
	GetJSON(key string, reply interface{}) error
	GetString(key string) (string, error)
	GetInt(key string) (int, error)
	SetJSON(key string, val interface{}, timeout int64) error
	SetString(key, val string, timeout int64) error
	Set(key string, val interface{}, timeout int64) error
	IsExist(key string) bool
	Delete(key string) error
	TTL(key string) (time.Duration, error)
	IncrBy(key string, value int64, ttl int64) (int64, error)
	HIncrBy(key, field string, incr int64, ttl int64) (int64, error)
	HGet(key, field string) (string, error)
	Expire(key string, expiration int64) (bool, error)
	InLock(key string, f func() (interface{}, error), ttl int64) (interface{}, error)
	OnceInTime(key string, f func() (interface{}, error), ttl int64) (interface{}, error)
	LPush(key string, values ...interface{}) (int64, error)
	RPop(key string) (string, error)
}
