package redis

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/base_lib/base_lib/z_base/file"
	"github.com/base_lib/base_lib/z_base/ljlog"
	"github.com/go-redis/redis/v8"
)

var (
	rdb  *redis.Client
	once sync.Once
)

// InitConfig 初始化配置并启动客户端
func InitConfig(path string) error {
	var rc RedisConfig
	if err := file.ReadConfigFile(&rc, path); err != nil {
		return fmt.Errorf("failed to read redis config: %w", err)
	}
	SetRedisConfig(&rc)
	InitRedisClient()
	return nil
}

// InitRedisClient 初始化连接池（单例）
func InitRedisClient() {
	once.Do(func() {
		conf := GetRedisConfig()
		rdb = redis.NewClient(&redis.Options{
			Addr:         conf.Addr,
			Password:     conf.Password,
			DB:           conf.Db,
			DialTimeout:  2 * time.Second,
			ReadTimeout:  1 * time.Second,
			WriteTimeout: 1 * time.Second,
			PoolSize:     15, // 建议增加连接池配置
			MinIdleConns: 5,
		})

		// 启动时检查连通性
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if _, err := rdb.Ping(ctx).Result(); err != nil {
			ljlog.LogError("Redis", fmt.Sprintf("Redis 连接失败: %v", err))
		}
	})
}

// GetClient 获取原始客户端以进行复杂操作（如事务、Pipeline）
func GetClient() *redis.Client {
	return rdb
}

/*------------------------------------ 字符串操作 ------------------------------------*/

// Set 设置值，带过期时间（0为永不过期）
func Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	err := rdb.Set(ctx, key, value, expiration).Err()
	if err != nil {
		ljlog.LogError("Redis", fmt.Sprintf("Redis Set key=%s: %v", key, err))
		return err
	}
	return nil
}

// Get 获取字符串值
func Get(ctx context.Context, key string) (string, error) {
	val, err := rdb.Get(ctx, key).Result()
	if err == redis.Nil {
		return "", nil // Key不存在不视作错误，返回空字符串
	} else if err != nil {
		ljlog.LogError("Redis", fmt.Sprintf("Redis Get key=%s: %v", key, err))
		return "", err
	}
	return val, nil
}

// Incr 自增并返回新值
func Incr(ctx context.Context, key string) (int64, error) {
	val, err := rdb.Incr(ctx, key).Result()
	if err != nil {
		ljlog.LogError("Redis", fmt.Sprintf("Redis Incr key=%s: %v", key, err))
		return 0, err
	}
	return val, nil
}

// Del 删除Key
func Del(ctx context.Context, key ...string) error {
	if err := rdb.Del(ctx, key...).Err(); err != nil {
		ljlog.LogError("Redis", fmt.Sprintf("Redis Del keys=%v: %v", key, err))
		return err
	}
	return nil
}

/*------------------------------------ List 操作 ------------------------------------*/

// RPush 右侧入队
func RPush(ctx context.Context, key string, values ...interface{}) (int64, error) {
	len, err := rdb.RPush(ctx, key, values...).Result()
	if err != nil {
		ljlog.LogError("Redis", fmt.Sprintf("Redis Incr key=%s: %v", key, err))
		return 0, err
	}
	return len, nil
}

// LPop 左侧出队
func LPop(ctx context.Context, key string) (string, error) {
	val, err := rdb.LPop(ctx, key).Result()
	if err == redis.Nil {
		return "", nil
	}
	if err != nil {
		ljlog.LogError("Redis", fmt.Sprintf("Redis LPop key=%s: %v", key, err))
		return "", err
	}
	return val, nil
}

/*------------------------------------ Hash 操作 ------------------------------------*/

// HSet 设置哈希字段
func HSet(ctx context.Context, key string, values ...interface{}) error {
	// values 支持 field, value, field, value ... 或 map[string]interface{}
	if err := rdb.HSet(ctx, key, values...).Err(); err != nil {
		ljlog.LogError("Redis", fmt.Sprintf("Redis HSet key=%s: %v", key, err))
		return err
	}
	return nil
}

// HGet 获取哈希字段值
func HGet(ctx context.Context, key, field string) (string, error) {
	val, err := rdb.HGet(ctx, key, field).Result()
	if err == redis.Nil {
		return "", nil
	}
	if err != nil {
		ljlog.LogError("Redis", fmt.Sprintf("Redis HGet key=%s field=%s: %v", key, field, err))
		return "", err
	}
	return val, nil
}

// HGetAll 获取整个哈希表
func HGetAll(ctx context.Context, key string) (map[string]string, error) {
	res, err := rdb.HGetAll(ctx, key).Result()
	if err != nil {
		ljlog.LogError("Redis", fmt.Sprintf("Redis HGetAll key=%s: %v", key, err))
		return nil, err
	}
	return res, nil
}

/*------------------------------------ Set 操作 ------------------------------------*/

// SAdd 向集合添加元素
func SAdd(ctx context.Context, key string, members ...interface{}) error {
	if err := rdb.SAdd(ctx, key, members...).Err(); err != nil {
		ljlog.LogError("Redis", fmt.Sprintf("Redis SAdd key=%s: %v", key, err))
		return err
	}
	return nil
}

// SIsMember 判断是否为集合成员
func SIsMember(ctx context.Context, key string, member interface{}) (bool, error) {
	exists, err := rdb.SIsMember(ctx, key, member).Result()
	if err != nil {
		ljlog.LogError("Redis", fmt.Sprintf("Redis SIsMember key=%s: %v", key, err))
		return false, err
	}
	return exists, nil
}

// Expire 设置过期时间
func Expire(ctx context.Context, key string, expiration time.Duration) error {
	if err := rdb.Expire(ctx, key, expiration).Err(); err != nil {
		ljlog.LogError("Redis", fmt.Sprintf("Redis Expire key=%s: %v", key, err))
		return err
	}
	return nil
}

// 使用教程
