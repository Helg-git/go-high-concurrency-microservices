package ch27

import (
	"fmt"
	"log"

	"github.com/hashicorp/consul/api"
)

// RegisterService 注册服务到 Consul
func RegisterService() error {
	// 创建 Consul 客户端，默认连接 localhost:8500
	config := api.DefaultConfig()
	client, err := api.NewClient(config)
	if err != nil {
		return fmt.Errorf("创建 Consul 客户端失败: %w", err)
	}

	// 定义服务注册信息
	registration := &api.AgentServiceRegistration{
		ID:      "order-service-01", // 服务实例唯一 ID
		Name:    "order-service",     // 服务名称
		Port:    8080,
		Address: "10.0.2.8",
		Check: &api.AgentServiceCheck{
			GRPC:     "10.0.2.8:8080", // 使用 gRPC 健康检查
			Interval: "10s",            // 每 10 秒检查一次
			Timeout:  "5s",             // 超时 5 秒
		},
	}

	// 执行注册
	err = client.Agent().ServiceRegister(registration)
	if err != nil {
		return fmt.Errorf("注册服务失败: %w", err)
	}
	log.Println("服务注册成功")
	return nil
}

// DiscoverService 发现服务：查询所有健康的实例
func DiscoverService(serviceName string) ([]string, error) {
	config := api.DefaultConfig()
	client, err := api.NewClient(config)
	if err != nil {
		return nil, err
	}

	// 查询所有健康的实例
	services, _, err := client.Health().Service(
		serviceName, // 服务名
		"",          // tag 过滤（留空表示不过滤）
		true,        // 只返回健康的实例
		nil,
	)
	if err != nil {
		return nil, err
	}

	// 提取地址列表
	var addrs []string
	for _, entry := range services {
		addr := fmt.Sprintf("%s:%d",
			entry.Service.Address,
			entry.Service.Port,
		)
		addrs = append(addrs, addr)
	}
	return addrs, nil
}
