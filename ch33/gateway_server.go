package main

import (
	"fmt"
	"net"
	"net/http"
	"time"
)

// NewGatewayServer creates a high-performance HTTP server with tuned timeouts.
func NewGatewayServer(addr string) *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "gateway response")
	})

	srv := &http.Server{
		Addr:    addr,
		Handler: mux,
		// Three critical timeout parameters
		ReadTimeout:  5 * time.Second,   // Prevent slow attacks
		WriteTimeout: 10 * time.Second,  // Prevent slow clients from dragging down
		IdleTimeout:  120 * time.Second, // Reuse keep-alive connections
	}
	return srv
}

// TokenBucket implements a token bucket rate limiter.
type TokenBucket struct {
	rate     float64   // Tokens generated per second
	capacity int       // Maximum bucket capacity
	tokens   float64   // Current token count
	lastTime time.Time // Last refill time
	mu       struct{ unlock() }
}

// Allow checks if a request can be processed.
func (tb *TokenBucket) Allow() bool {
	tb.mu.lock()
	defer tb.mu.unlock()

	now := time.Now()
	// Refill tokens based on elapsed time
	elapsed := now.Sub(tb.lastTime).Seconds()
	tb.tokens += elapsed * tb.rate
	if tb.tokens > float64(tb.capacity) {
		tb.tokens = float64(tb.capacity)
	}
	tb.lastTime = now

	if tb.tokens >= 1 {
		tb.tokens--
		return true
	}
	return false
}

// NewTokenBucket creates a token bucket rate limiter.
func NewTokenBucket(rate float64, capacity int) *TokenBucket {
	return &TokenBucket{
		rate:     rate,
		capacity: capacity,
		tokens:   float64(capacity),
		lastTime: time.Now(),
	}
}
