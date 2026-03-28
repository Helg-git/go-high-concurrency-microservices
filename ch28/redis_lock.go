package ch28

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// TryLock Redis 分布式锁——SETNX + EXPIRE 两步操作（非原子，有死锁风险）
func TryLock(ctx context.Context, rdb *redis.Client, key string, ttl time.Duration) (bool, error) {
	ok, err := rdb.SetNX(ctx, key, "locked", ttl).Result()
	if err != nil {
		return false, err
	}
	return ok, nil
}

// Unlock Redis 分布式锁——简单删除
func Unlock(ctx context.Context, rdb *redis.Client, key string) error {
	_, err := rdb.Del(ctx, key).Result()
	return err
}

// TryLockAtomic 原子方案：SET 的 NX + EX 选项（Redis 2.6.12+）
// 一条命令完成：key 不存在才设置，同时设过期时间
func TryLockAtomic(ctx context.Context, rdb *redis.Client, key string,
	value string, ttl time.Duration) (bool, error) {
	result, err := rdb.SetNX(ctx, key, value, ttl).Result()
	return result, err
}

// UnlockScript 预编译的 Lua 脚本——原子性释放锁
// 先检查 value 是否匹配，再删除 key
var UnlockScript = redis.NewScript(`
    if redis.call("GET", KEYS[1]) == ARGV[1] then
        return redis.call("DEL", KEYS[1])
    else
        return 0
    end
`)

// UnlockWithScript 用 Lua 脚本安全释放锁
func UnlockWithScript(ctx context.Context, rdb *redis.Client, key, value string) error {
	_, err := UnlockScript.Run(ctx, rdb, []string{key}, value).Result()
	return err
}

// AcquireLockWithRetry 带重试的加锁（生产级写法）
func AcquireLockWithRetry(ctx context.Context, rdb *redis.Client,
	key, value string, ttl, timeout time.Duration) (bool, error) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		ok, err := TryLockAtomic(ctx, rdb, key, value, ttl)
		if err != nil {
			return false, err
		}
		if ok {
			return true, nil
		}
		// 短暂等待后重试
		select {
		case <-ctx.Done():
			return false, ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
	return false, nil
}

// 占位使用
var _ = fmt.Sprintf
