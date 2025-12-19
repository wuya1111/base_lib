package redis

import (
	"sync/atomic"
	"unsafe"
)

type RedisConfig struct {
	Addr         string
	Password     string
	Db           int
	PoolSize     int
	MinIdleConns int
}

var redisConfig unsafe.Pointer

func SetRedisConfig(c *RedisConfig) {
	atomic.StorePointer(&redisConfig, unsafe.Pointer(c))
}

func GetRedisConfig() *RedisConfig {
	var c = (*RedisConfig)(atomic.LoadPointer(&redisConfig))
	if c == nil {
		return nil
	}
	return (c)
}
