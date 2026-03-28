package main
import (
    "sync"
)

var rwmu sync.RWMutex

// 读锁：多个 Goroutine 可以同时持有
rwmu.RLock()
value := sharedData
rwmu.RUnlock()

// 写锁：独占，其他读写都不能进行
rwmu.Lock()
sharedData = newValue
rwmu.Unlock()

