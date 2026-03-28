package main

import (
	"sync"
)

// Backend represents a backend server instance.
type Backend struct {
	URL             string
	Weight          int
	currentWeight   int // For smooth round-robin
	effectiveWeight int
}

// WeightedRoundRobin implements Nginx's smooth weighted round-robin algorithm.
type WeightedRoundRobin struct {
	backends []*Backend
	mu       sync.Mutex
}

// Next selects the next backend using smooth weighted round-robin.
func (wrr *WeightedRoundRobin) Next() string {
	wrr.mu.Lock()
	defer wrr.mu.Unlock()

	var best *Backend
	total := 0
	for _, b := range wrr.backends {
		total += b.effectiveWeight
		b.currentWeight += b.effectiveWeight
		if best == nil || b.currentWeight > best.currentWeight {
			best = b
		}
	}
	if best != nil {
		best.currentWeight -= total
		return best.URL
	}
	return ""
}

// NewWeightedRoundRobin creates a weighted round-robin load balancer.
func NewWeightedRoundRobin(backends []*Backend) *WeightedRoundRobin {
	for _, b := range backends {
		b.effectiveWeight = b.Weight
	}
	return &WeightedRoundRobin{backends: backends}
}
