package main

import (
    "fmt"
    "runtime"
    "sync"
    "time"
)

func cpuBoundTask(id int, wg *sync.WaitGroup) {
    defer wg.Done()
    // 模拟 CPU 密集计算
    sum := 0
    for i := 0; i < 100000000; i++ {
        sum += i
    }
    fmt.Printf("Task %d done, sum=%d
", id, sum)
}

func main() {
    runtime.GOMAXPROCS(4) // 根据实际 CPU 核心数调整

    var wg sync.WaitGroup
    start := time.Now()

    for i := 0; i < 8; i++ {
        wg.Add(1)
        go cpuBoundTask(i, &wg)
    }

    wg.Wait()
    fmt.Printf("Total time: %v
", time.Since(start))
}

