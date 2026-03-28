package main

import (
	"errors"
	"sync"
	"time"
)

// ErrCircuitOpen is returned when the circuit breaker is open.
var ErrCircuitOpen = errors.New("circuit breaker is open")

// CircuitBreaker implements a three-state circuit breaker pattern.
type CircuitBreaker struct {
	maxFailures int           // Consecutive failures to trigger
	resetTime   time.Duration // Time before attempting recovery
	failures    int
	state       int // 0=closed 1=open 2=half-open
	lastFail    time.Time
	mu          sync.Mutex
}

// NewCircuitBreaker creates a new circuit breaker.
func NewCircuitBreaker(maxFailures int, resetTime time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		maxFailures: maxFailures,
		resetTime:   resetTime,
	}
}

// Call executes fn with circuit breaker protection.
func (cb *CircuitBreaker) Call(fn func() error) error {
	cb.mu.Lock()
	if cb.state == 1 {
		if time.Since(cb.lastFail) > cb.resetTime {
			cb.state = 2 // Enter half-open, allow one probe request
		} else {
			cb.mu.Unlock()
			return ErrCircuitOpen
		}
	}
	cb.mu.Unlock()

	err := fn()

	cb.mu.Lock()
	defer cb.mu.Unlock()
	if err != nil {
		cb.failures++
		cb.lastFail = time.Now()
		if cb.failures >= cb.maxFailures {
			cb.state = 1 // Open circuit
		}
		return err
	}
	cb.failures = 0
	cb.state = 0
	return nil
}
