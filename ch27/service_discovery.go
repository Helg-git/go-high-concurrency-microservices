package ch27

import (
	"context"
	"fmt"
	"log"
	"math/rand"

	"github.com/hashicorp/consul/api"
	// pb "your-module/user" // 依赖生成的 protobuf 代码
	// "google.golang.org/grpc"
)

// StartUserServer 用户服务启动并注册到 Consul（伪代码）
func StartUserServer() {
	// 1. 启动 gRPC 服务
	// s := grpc.NewServer()
	// pb.RegisterUserServiceServer(s, &userServer{})
	// lis, _ := net.Listen("tcp", ":8081")
	// go s.Serve(lis)

	// 2. 注册到 Consul
	config := api.DefaultConfig()
	client, err := api.NewClient(config)
	if err != nil {
		log.Fatal(err)
	}
	client.Agent().ServiceRegister(&api.AgentServiceRegistration{
		ID:      "user-service-01",
		Name:    "user-service",
		Port:    8081,
		Address: "10.0.1.5",
		Check: &api.AgentServiceCheck{
			GRPC:     "10.0.1.5:8081",
			Interval: "10s",
			Timeout:  "5s",
		},
	})
	log.Println("用户服务启动并注册成功")
}

// CallUserService 订单服务发现并调用用户服务（伪代码）
func CallUserService(userID int64) (interface{}, error) {
	// 1. 从 Consul 发现用户服务
	config := api.DefaultConfig()
	client, err := api.NewClient(config)
	if err != nil {
		return nil, err
	}
	entries, _, err := client.Health().Service(
		"user-service", "", true, nil,
	)
	if err != nil {
		return nil, err
	}

	// 2. 简单的随机负载均衡
	entry := entries[rand.Intn(len(entries))]
	addr := fmt.Sprintf("%s:%d",
		entry.Service.Address,
		entry.Service.Port,
	)

	// 3. 建立 gRPC 连接并调用
	// conn, _ := grpc.Dial(addr, grpc.WithInsecure())
	// defer conn.Close()
	// return pb.NewUserServiceClient(conn).GetUser(
	//     context.Background(),
	//     &pb.GetUserRequest{Id: userID},
	// )
	return addr, nil // 返回选中的地址
}

// 占位使用
var _ = context.Background
