package ch29

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/singleflight"
)

var sf singleflight.Group

// User 用户结构（示意）
type User struct {
	ID   int64
	Name string
}

// GetUserWithSingleflight 用 singleflight 解决缓存击穿
// 同一个 key 的并发请求，只放一个去查数据库，其他人等着拿结果
func GetUserWithSingleflight(ctx context.Context, rdb *redis.Client, id int64) (*User, error) {
	key := fmt.Sprintf("user:%d", id)
	val, err := rdb.Get(ctx, key).Result()
	if err == nil {
		// return fromJSON(val), nil
		return &User{ID: id, Name: val}, nil
	}

	// singleflight 保证同一个 key 只有一个请求查库
	v, err, _ := sf.Do(key, func() (interface{}, error) {
		// double check：可能上一个请求已经回填了缓存
		val, err := rdb.Get(ctx, key).Result()
		if err == nil {
			return &User{ID: id, Name: val}, nil
		}
		// user, err := db.QueryUser(ctx, id)
		// if err != nil { return nil, err }
		// rdb.Set(ctx, key, toJSON(user), 30*time.Minute)
		user := &User{ID: id, Name: fmt.Sprintf("user_%d", id)}
		rdb.Set(ctx, key, user.Name, 30*time.Minute)
		return user, nil
	})
	if err != nil {
		return nil, err
	}
	return v.(*User), nil
}

// SetWithRandomTTL 给过期时间加随机偏移——防止缓存雪崩
func SetWithRandomTTL(ctx context.Context, rdb *redis.Client, key, value string, baseTTL time.Duration) {
	randomOffset := time.Duration(rand.Intn(600)) * time.Second
	rdb.Set(ctx, key, value, baseTTL+randomOffset)
}

// UpdateUser Cache Aside 策略：先更新数据库再删除缓存
func UpdateUser(ctx context.Context, rdb *redis.Client, user *User) error {
	// if err := db.UpdateUser(ctx, user); err != nil {
	//     return err
	// }
	key := fmt.Sprintf("user:%d", user.ID)
	if err := rdb.Del(ctx, key).Err(); err != nil {
		// mq.Publish("cache:invalidate", key) // 异步重试
		fmt.Printf("缓存删除失败，已投递重试队列: %s\n", key)
	}
	return nil
}

// UpdateUserWithDoubleDelete 延迟双删
func UpdateUserWithDoubleDelete(ctx context.Context, rdb *redis.Client, user *User) error {
	key := fmt.Sprintf("user:%d", user.ID)
	rdb.Del(ctx, key) // 第一次删除
	// if err := db.UpdateUser(ctx, user); err != nil {
	//     return err
	// }
	go func() {
		time.Sleep(500 * time.Millisecond) // 延迟后再删一次
		rdb.Del(context.Background(), key)
	}()
	return nil
}
