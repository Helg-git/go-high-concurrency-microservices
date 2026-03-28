package main

import (
	"fmt"
	"time"

	"sync"
)

// OrderCache implements a three-level cache (L1 local → L2 Redis → L3 DB).
type OrderCache struct {
	local sync.Map
}

// GetOrder retrieves an order using the three-level cache strategy.
func (c *OrderCache) GetOrder(orderID int64) (interface{}, error) {
	if v, ok := c.local.Load(orderID); ok {
		return v, nil
	}

	// L2: Redis
	// L3: Database
	time.Sleep(10 * time.Millisecond)
	result := fmt.Sprintf("order-%d", orderID)
	c.local.Store(orderID, result)
	return result, nil
}

// RouteStrategy determines routing for the strangler fig pattern.
func RouteStrategy(userID int64) string {
	if userID%100 < 10 {
		return "microservice"
	}
	return "monolith"
}

// Gateway represents the API Gateway for routing.
type Gateway struct {
	orderServiceProxy func()
	monolithProxy     func()
}

// RouteOrderCreate routes order creation based on grayscale strategy.
func (g *Gateway) RouteOrderCreate(userID int64) {
	switch RouteStrategy(userID) {
	case "microservice":
		g.orderServiceProxy()
	default:
		g.monolithProxy()
	}
}
