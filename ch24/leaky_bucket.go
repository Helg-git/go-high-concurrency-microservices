package ch24

import (
	"sync"
	"time"
)

// LeakyBucket 漏桶限流器——匀速放行
// 关键特征：出口速率固定，不管入口流量多大，出口永远是匀速的
type LeakyBucket struct {
	rate     float64     // 每秒放行数量
	capacity int         // 桶容量
	water    int         // 当前水量
	lastLeak time.Time   // 上次漏水时间
	mu       sync.Mutex
}

// Allow 判断是否允许通过
func (lb *LeakyBucket) Allow() bool {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	// 先漏水：计算这段时间流出了多少
	now := time.Now()
	elapsed := now.Sub(lb.lastLeak).Seconds()
	leaked := int(elapsed * lb.rate)
	if leaked > 0 {
		if lb.water > leaked {
			lb.water -= leaked
		} else {
			lb.water = 0
		}
		lb.lastLeak = now
	}

	// 桶没满就加水（通过请求）
	if lb.water < lb.capacity {
		lb.water++
		return true
	}
	return false // 桶满了，拒绝
}
