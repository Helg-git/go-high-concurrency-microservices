package ch29

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// NewRedisClient 初始化 go-redis 连接
func NewRedisClient() *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:         "127.0.0.1:6379",
		Password:     "",               // 生产环境必须设密码
		DB:           0,                // 默认用 DB 0
		PoolSize:     100,              // 连接池大小，按并发量调整
		MinIdleConns: 10,               // 最小空闲连接，防止冷启动
		MaxRetries:   3,                // 命令重试次数
		DialTimeout:  5 * time.Second,  // 建连超时
		ReadTimeout:  3 * time.Second,  // 读超时
		WriteTimeout: 3 * time.Second,  // 写超时
	})
	return rdb
}

// GetUser 基本缓存读取（有穿透问题）
func GetUser(ctx context.Context, rdb *redis.Client, id int64) (interface{}, error) {
	key := fmt.Sprintf("user:%d", id)
	val, err := rdb.Get(ctx, key).Result()
	if err == redis.Nil {
		// 缓存没命中，查数据库
		// user, err := db.QueryUser(ctx, id)
		// if err != nil { return nil, err }
		// rdb.Set(ctx, key, toJSON(user), 30*time.Minute)
		// return user, nil
		return nil, nil
	}
	return val, nil
}

// GetUserWithEmptyCache 缓存空值——防止缓存穿透
func GetUserWithEmptyCache(ctx context.Context, rdb *redis.Client, id int64) (interface{}, error) {
	key := fmt.Sprintf("user:%d", id)
	val, err := rdb.Get(ctx, key).Result()
	if err == redis.Nil {
		// user, err := db.QueryUser(ctx, id)
		// if err != nil { return nil, err }
		// if user == nil {
		//     // 缓存空值，设置较短过期时间防止占内存
		//     rdb.Set(ctx, key, "NIL", 5*time.Minute)
		//     return nil, ErrUserNotFound
		// }
		// rdb.Set(ctx, key, toJSON(user), 30*time.Minute)
		// return user, nil
		return nil, nil
	}
	return val, nil
}

// BatchGetUsers Pipeline 批量操作——10 条命令的网络延迟从 10RTT 降到 1RTT
func BatchGetUsers(ctx context.Context, rdb *redis.Client, ids []int64) (map[int64]string, error) {
	pipe := rdb.Pipeline()
	cmds := make(map[int64]*redis.StringCmd)
	for _, id := range ids {
		key := fmt.Sprintf("user:%d", id)
		cmds[id] = pipe.Get(ctx, key)
	}
	_, err := pipe.Exec(ctx) // 一次性发送所有命令
	if err != nil && err != redis.Nil {
		return nil, err
	}
	result := make(map[int64]string)
	for id, cmd := range cmds {
		if cmd.Err() == nil {
			result[id] = cmd.Val()
		}
	}
	return result, nil
}
