package main
import (
    "fmt"
    "time"
)

// 无缓冲：发送和接收必须同时就绪
func main() {
    ch := make(chan int)

    go func() {
        fmt.Println("G2 准备接收...")
        val := <-ch
        fmt.Println("G2 收到:", val)
    }()

    time.Sleep(100 * time.Millisecond) // 确保 G2 先就绪
    fmt.Println("G1 发送中...")
    ch <- 42
    fmt.Println("G1 发送完成")

    time.Sleep(100 * time.Millisecond)
}

