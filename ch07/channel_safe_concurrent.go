package main
import (
    "fmt"
)

// 这段代码是安全的——channel 内部有锁保护
func main() {
    ch := make(chan int, 100)

    // 10 个 goroutine 并发发送
    for i := 0; i < 10; i++ {
        go func(n int) {
            ch <- n
        }(i)
    }

    // 主 goroutine 接收
    for i := 0; i < 10; i++ {
        fmt.Println(<-ch)
    }
}

