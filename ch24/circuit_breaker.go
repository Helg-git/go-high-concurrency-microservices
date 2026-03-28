package ch24

import (
	"sync"
	"time"
)

const (
	StateClosed   int32 = 0 // 关闭——正常放行
	StateOpen     int32 = 1 // 打开——直接拒绝
	StateHalfOpen int32 = 2 // 半开——放行少量请求探测
)

// CircuitBreaker 熔断器
type CircuitBreaker struct {
	maxRequests  uint32        // 半开态最大探测请求数
	failureRate  float64       // 失败率阈值（0-1）
	timeout      time.Duration // 熔断超时（多久后进入半开）
	state        int32         // 0=关闭 1=打开 2=半开
	failures     int32         // 统计窗口内失败次数
	successes    int32         // 统计窗口内成功次数
	lastFailTime time.Time     // 最近一次失败时间
	openTime     time.Time     // 进入打开状态的时间（用于超时判断）
	mu           sync.Mutex
}

// Allow 判断是否放行
func (cb *CircuitBreaker) Allow() bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	// 检查是否应该从打开切到半开
	if cb.state == StateOpen {
		if time.Since(cb.openTime) > cb.timeout {
			cb.state = StateHalfOpen
			cb.failures = 0
			cb.successes = 0
		} else {
			return false // 仍在熔断，拒绝请求
		}
	}
	return true
}

// RecordSuccess 记录成功
func (cb *CircuitBreaker) RecordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.successes++
	// 半开态下，成功数达标就关闭熔断
	if cb.state == StateHalfOpen &&
		uint32(cb.successes) >= cb.maxRequests {
		cb.state = StateClosed
	}
}

// RecordFailure 记录失败
func (cb *CircuitBreaker) RecordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.failures++
	cb.lastFailTime = time.Now()
	// 计算失败率，超过阈值就打开熔断
	total := cb.failures + cb.successes
	if total == 0 {
		return
	}
	rate := float64(cb.failures) / float64(total)
	if rate >= cb.failureRate {
		if cb.state != StateOpen {
			cb.openTime = time.Now()
		}
		cb.state = StateOpen
	}
}
