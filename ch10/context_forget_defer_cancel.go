package main
import (
    "context"
    "time"
)

// 错误：没有 defer cancel()，资源泄漏
func doSomething() {
    ctx, _ := context.WithTimeout(context.Background(), 3*time.Second)
    // 忘了 defer cancel()，内部的 timer 不会被回收
    doWork(ctx)
}

// 正确
func doSomething() {
    ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
    defer cancel() // 确保资源释放
    doWork(ctx)
}

