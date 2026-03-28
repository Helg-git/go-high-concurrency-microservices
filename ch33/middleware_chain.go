package main

import (
	"net"
	"net/http"
	"time"
)

// OptimizedTransport is the HTTP transport with tuned connection pool for gateway.
var OptimizedTransport = &http.Transport{
	MaxIdleConnsPerHost: 100,          // Max idle connections per host
	MaxIdleConns:        500,          // Global max idle connections
	IdleConnTimeout:     90 * time.Second,
	DialContext: (&net.Dialer{
		Timeout:   3 * time.Second,
		KeepAlive: 30 * time.Second,
	}).DialContext,
}

// Middleware is a function that wraps an http.Handler.
type Middleware func(http.Handler) http.Handler

// BuildChain builds a middleware chain from outer to inner.
func BuildChain(handler http.Handler, middlewares ...Middleware) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}
