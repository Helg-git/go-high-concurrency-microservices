package ch27

import (
	"context"
	"fmt"
	"log"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

// RegisterWithEtcd 用 etcd 注册服务（Lease 机制）
func RegisterWithEtcd() error {
	cli, err := clientv3.New(clientv3.Config{
		Endpoints: []string{"localhost:2379"},
	})
	if err != nil {
		return err
	}
	defer cli.Close()

	// 创建租约，10 秒过期
	leaseResp, err := cli.Grant(context.Background(), 10)
	if err != nil {
		return err
	}

	// 注册服务：key = 服务名/实例ID，value = 地址
	key := "/services/order-service/instance-01"
	value := "10.0.2.8:8080"

	_, err = cli.Put(context.Background(), key, value,
		clientv3.WithLease(leaseResp.ID),
	)
	if err != nil {
		return err
	}
	log.Println("服务注册成功")

	// 保持租约续约，否则 10 秒后自动注销
	keepAliveCh, err := cli.KeepAlive(context.Background(), leaseResp.ID)
	if err != nil {
		return err
	}
	// 阻塞读取，保持续约
	for ka := range keepAliveCh {
		_ = ka // 续约成功，忽略
	}

	return nil
}

// DiscoverFromEtcd 从 etcd 发现服务
func DiscoverFromEtcd(serviceName string) ([]string, error) {
	cli, err := clientv3.New(clientv3.Config{
		Endpoints: []string{"localhost:2379"},
	})
	if err != nil {
		return nil, err
	}
	defer cli.Close()

	// 按前缀查询所有实例
	prefix := fmt.Sprintf("/services/%s/", serviceName)
	resp, err := cli.Get(context.Background(), prefix,
		clientv3.WithPrefix(),
	)
	if err != nil {
		return nil, err
	}

	var addrs []string
	for _, kv := range resp.Kvs {
		addrs = append(addrs, string(kv.Value))
	}
	return addrs, nil
}

// WatchService 监听服务上下线变化
func WatchService(serviceName string) {
	cli, err := clientv3.New(clientv3.Config{
		Endpoints: []string{"localhost:2379"},
	})
	if err != nil {
		return
	}
	defer cli.Close()

	prefix := fmt.Sprintf("/services/%s/", serviceName)
	rch := cli.Watch(context.Background(), prefix,
		clientv3.WithPrefix(),
	)

	// 阻塞等待变化
	for wresp := range rch {
		for _, ev := range wresp.Events {
			if ev.Type == clientv3.EventTypePut {
				log.Printf("服务上线: %s -> %s",
					string(ev.Kv.Key), string(ev.Kv.Value))
			} else if ev.Type == clientv3.EventTypeDelete {
				log.Printf("服务下线: %s", string(ev.Kv.Key))
			}
		}
	}
}
