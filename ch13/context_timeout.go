package main

import (
	"context"
	"fmt"
	"time"
)

func (s *Server) handleOrder(ctx context.Context, orderID string) error {
	childCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	resp, err := s.client.GetOrder(childCtx, orderID)
	if err != nil {
		if childCtx.Err() == context.DeadlineExceeded {
			return fmt.Errorf("获取订单超时")
		}
		return err
	}
	return processOrder(resp)
}

type Server struct {
	client *OrderClient
}

type OrderClient struct{}

func (c *OrderClient) GetOrder(ctx context.Context, id string) (string, error) {
	return "order-data", nil
}

func processOrder(data string) error {
	fmt.Println(data)
	return nil
}

func main() {
	s := &Server{client: &OrderClient{}}
	_ = s.handleOrder(context.Background(), "123")
}
