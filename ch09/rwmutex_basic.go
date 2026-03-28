package main

// Mutex 内部的两个关键字段（简化版）
type Mutex struct {
    state int32  // 状态位：标记锁是否被持有、是否有等待者
    sema  uint32 // 信号量：用于阻塞和唤醒 Goroutine
}

