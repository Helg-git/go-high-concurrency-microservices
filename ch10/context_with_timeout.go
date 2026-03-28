package main
import (
    "context"
)

ctx, cancel := context.WithCancel(parentCtx)

// 某个条件满足时，手动取消
cancel() // 关闭 ctx.Done()，所有监听的 Goroutine 收到信号

