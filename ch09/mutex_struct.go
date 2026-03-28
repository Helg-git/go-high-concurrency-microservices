package main
import (
    "sync"
)

var mu sync.Mutex

mu.Lock()   // 加锁，如果锁已被占用就阻塞等待
// 临界区：同一时间只有一个 Goroutine 能进来
mu.Unlock() // 解锁

