package ch28

import (
	"context"
	"log"
	"time"

	"go.etcd.io/etcd/client/v3"
	"go.etcd.io/etcd/client/v3/concurrency"
)

// EtcdLockDemo etcd 分布式锁示例
func EtcdLockDemo() {
	cli, err := clientv3.New(clientv3.Config{
		Endpoints:   []string{"localhost:2379"},
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer cli.Close()

	// 创建 Session，底层自动维护 Lease + KeepAlive
	session, err := concurrency.NewSession(cli, concurrency.WithTTL(10))
	if err != nil {
		log.Fatal(err)
	}
	defer session.Close()

	// 创建锁对象
	mutex := concurrency.NewMutex(session, "/locks/coupon/1001")

	// 加锁（阻塞直到成功）
	err = mutex.Lock(context.Background())
	if err != nil {
		return // 加锁失败
	}
	defer mutex.Unlock(context.Background())

	// 拿到锁了，执行业务逻辑
	deductCouponStock(1001)
}

// EtcdTryLockDemo 非阻塞模式：加锁失败立即返回
func EtcdTryLockDemo() {
	cli, _ := clientv3.New(clientv3.Config{
		Endpoints:   []string{"localhost:2379"},
		DialTimeout: 5 * time.Second,
	})
	defer cli.Close()

	session, _ := concurrency.NewSession(cli, concurrency.WithTTL(10))
	defer session.Close()

	mutex := concurrency.NewMutex(session, "/locks/coupon/1001")

	// 非阻塞：加锁失败立即返回
	err := mutex.TryLock(context.Background())
	if err != nil {
		// 锁被别人占了，走降级逻辑
		return
	}
	defer mutex.Unlock(context.Background())

	deductCouponStock(1001)
}

func deductCouponStock(id int) {
	log.Printf("扣减库存: %d", id)
}
