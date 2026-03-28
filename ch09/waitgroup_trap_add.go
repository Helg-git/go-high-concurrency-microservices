package main
import (
    "fmt"
    "sync"
)

var wg sync.WaitGroup

for i := 0; i < 5; i++ {
    wg.Add(1) // 计数器 +1，必须在 Goroutine 启动前调用
    go func(id int) {
        defer wg.Done() // 计数器 -1
        fmt.Printf("worker %d done
", id)
    }(i)
}

wg.Wait() // 阻塞，直到计数器归零
fmt.Println("all done")

