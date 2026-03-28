package main

import (
    "fmt"
    "runtime"
)

func main() {
    // 获取当前 Goroutine 的 ID（需要用 runtime.Stack）
    println("main goroutine id")
    go func() {
        println("new goroutine id")
    }()

    // 观察 Goroutine 数量变化
    fmt.Println("Goroutines:", runtime.NumGoroutine()) // 2
    runtime.Gosched()
    fmt.Println("After Gosched:", runtime.NumGoroutine()) // 1
}

