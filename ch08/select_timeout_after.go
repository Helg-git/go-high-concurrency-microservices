package main
import (
    "fmt"
    "time"
)

func main() {
    ch := make(chan int)

    go func() {
        // 模拟耗时操作
        time.Sleep(3 * time.Second)
        ch <- 42
    }()

    select {
    case v := <-ch:
        fmt.Println("收到:", v)
    case <-time.After(2 * time.Second):
        fmt.Println("超时了，不等了")
    }
}

