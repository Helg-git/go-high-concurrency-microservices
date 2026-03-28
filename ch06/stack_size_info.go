package main

import (
    "fmt"
    "runtime"
)

func main() {
    fmt.Printf("初始栈大小: %d bytes
", 2<<10) // 2048 = 2KB
    fmt.Printf("最大栈大小: %d MB
", 1<<30/1024/1024) // 1024 MB = 1GB

    // 查看当前 Goroutine 数量
    go func() {
        fmt.Printf("当前 Goroutine 数: %d
", runtime.NumGoroutine())
    }()
    runtime.Gosched()
}

