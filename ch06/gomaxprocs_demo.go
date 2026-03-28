package main

import (
    "fmt"
    "runtime"
)

func main() {
    // 设置 P 的数量为 1，方便观察调度行为
    runtime.GOMAXPROCS(1)
    // 创建多个 Goroutine
    for i := 0; i < 5; i++ {
        go func(id int) {
            fmt.Printf("Goroutine %d running
", id)
        }(i)
    }
    // 主 Goroutine 主动让出 CPU
    runtime.Gosched()
    fmt.Println("main done")
}

