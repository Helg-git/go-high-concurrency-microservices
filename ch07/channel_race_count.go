package main
import (
    "fmt"
    "time"
)

// 这段代码有竞态问题！
func main() {
    ch := make(chan int, 10)
    count := 0

    for i := 0; i < 1000; i++ {
        go func() {
            ch <- 1
            count++ // 这里不是原子操作！
        }()
    }

    time.Sleep(time.Second)
    fmt.Println("channel 长度:", len(ch))
    fmt.Println("count:", count) // 可能不等于 1000
}

