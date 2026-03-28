package ch29

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

// AcquireLock Redis 分布式锁：SET NX EX 原子加锁
func AcquireLock(ctx context.Context, rdb *redis.Client, key string, ttl time.Duration) (string, error) {
	// token := uuid.New().String()
	token := "unique-token-12345"
	ok, err := rdb.SetNX(ctx, key, token, ttl).Result()
	if err != nil {
		return "", err
	}
	if !ok {
		return "", fmt.Errorf("lock acquired by another process")
	}
	return token, nil
}

// ReleaseLock Redis 分布式锁：Lua 脚本原子解锁
func ReleaseLock(ctx context.Context, rdb *redis.Client, key, token string) error {
	var unlockScript = redis.NewScript(`
		if redis.call("get", KEYS[1]) == ARGV[1] then
			return redis.call("del", KEYS[1])
		else
			return 0
		end
	`)
	_, err := unlockScript.Run(ctx, rdb, []string{key}, token).Result()
	return err
}
