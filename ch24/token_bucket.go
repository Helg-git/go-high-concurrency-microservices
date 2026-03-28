package ch24

import (
	"net/http"

	"golang.org/x/time/rate"
)

// TokenBucketDemo 令牌桶限流器——Go 标准库 golang.org/x/time/rate
// 每秒生成 100 个令牌，桶容量 200（允许 200 的突发）
func TokenBucketDemo() {
	limiter := rate.NewLimiter(100, 200)

	handler := func(w http.ResponseWriter, r *http.Request) {
		if !limiter.Allow() {
			http.Error(w, "too many requests", http.StatusTooManyRequests)
			return
		}
		// 正常处理请求...
		w.Write([]byte("ok"))
	}
	_ = handler
}

// RateLimitMiddleware 限流中间件
func RateLimitMiddleware(rps rate.Limit, burst int) func(http.Handler) http.Handler {
	limiter := rate.NewLimiter(rps, burst)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !limiter.Allow() {
				http.Error(w, "too many requests", http.StatusTooManyRequests)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
