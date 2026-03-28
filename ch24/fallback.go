package ch24

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// FetchWithFallback 带降级的 HTTP 调用
func FetchWithFallback(url string, fallback func() ([]byte, error)) ([]byte, error) {
	cb := &CircuitBreaker{
		maxRequests: 3,
		failureRate: 0.5,
		timeout:     10 * time.Second,
	}

	if !cb.Allow() {
		return fallback() // 熔断中，直接走降级
	}

	resp, err := http.Get(url)
	if err != nil {
		cb.RecordFailure()
		return fallback() // 请求失败，走降级
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 500 {
		cb.RecordFailure()
		return fallback() // 服务端错误，走降级
	}

	cb.RecordSuccess()
	return io.ReadAll(resp.Body)
}

// LocalCacheFallback 降级函数示例：返回本地缓存
func LocalCacheFallback() ([]byte, error) {
	data, err := os.ReadFile("cache/recommendations.json")
	if err != nil {
		return []byte("[]"), nil // 连缓存都没有，返回空数组
	}
	return data, nil
}

// GetCachedResponse 从本地缓存获取兜底数据（示意）
func GetCachedResponse(path string) interface{} {
	fmt.Printf("returning cached response for %s\n", path)
	return map[string]interface{}{"data": "cached", "path": path}
}
