package main

import (
	"context"
	"encoding/json"
)

// OrderService implements the gRPC OrderServiceServer.
type OrderService struct {
	// db      *gorm.DB
	userCli interface {
		GetUser(ctx context.Context, req interface{}) (interface{}, error)
	}
	prodCli interface {
		DeductStock(ctx context.Context, req interface{}) (interface{}, error)
	}
}

// CreateOrder creates a new order with distributed transaction handling.
func (s *OrderService) CreateOrder(ctx context.Context, req *CreateOrderReq) (*CreateOrderResp, error) {
	_, err := s.userCli.GetUser(ctx, map[string]interface{}{"UserId": req.UserID})
	if err != nil {
		return nil, err
	}

	for _, item := range req.Items {
		_, err = s.prodCli.DeductStock(ctx, map[string]interface{}{
			"ProductId": item.ProductID, "Quantity": item.Quantity,
		})
		if err != nil {
			s.rollbackStock(ctx, req.Items, item.ProductID)
			return nil, err
		}
	}

	return &CreateOrderResp{Status: "created", Message: "order created successfully"}, nil
}

func (s *OrderService) rollbackStock(ctx context.Context, items []OrderItem, currentProductID int64) {
	for _, item := range items {
		if item.ProductID == currentProductID {
			break
		}
		s.prodCli.DeductStock(ctx, map[string]interface{}{
			"ProductId": item.ProductID, "Quantity": -item.Quantity,
		})
	}
}

type CreateOrderReq struct {
	UserID int64
	Items  []OrderItem
}

type CreateOrderResp struct {
	OrderID int64
	Status  string
	Message string
}

type OrderItem struct {
	ProductID int64
	Quantity  int32
}

// OrderCreatedEvent represents an order created event for Kafka.
type OrderCreatedEvent struct {
	OrderID   int64
	ProductID int64
	Quantity  int32
	Amount    float64
}

// InventoryDeductedEvent represents an inventory deducted event.
type InventoryDeductedEvent struct {
	OrderID   int64
	ProductID int64
	Amount    float64
}

// PaymentFailedEvent represents a payment failed event.
type PaymentFailedEvent struct {
	OrderID   int64
	ProductID int64
	Quantity  int32
}

// OnOrderCreated handles the order created event (Saga orchestration).
func (s *OrderService) OnOrderCreated(msg []byte) error {
	var event OrderCreatedEvent
	json.Unmarshal(msg, &event)

	_, err := s.prodCli.DeductStock(context.Background(), map[string]interface{}{
		"ProductId": event.ProductID, "Quantity": event.Quantity,
	})
	if err != nil {
		return err
	}

	data, _ := json.Marshal(InventoryDeductedEvent{
		OrderID: event.OrderID, ProductID: event.ProductID, Amount: event.Amount,
	})
	_ = data
	return nil
}

// OnPaymentFailed handles payment failure — compensates and rolls back stock.
func (s *OrderService) OnPaymentFailed(msg []byte) error {
	var event PaymentFailedEvent
	json.Unmarshal(msg, &event)

	s.prodCli.DeductStock(context.Background(), map[string]interface{}{
		"ProductId": event.ProductID, "Quantity": -event.Quantity,
	})
	return nil
}
