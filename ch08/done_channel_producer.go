package main
import (
    "fmt"
)

func producer(id int, ch chan<- int, done <-chan struct{}) {
    for {
        select {
        case ch <- id:
            // 正常发送
        case <-done:
            // 收到关闭信号，退出
            fmt.Printf("生产者 %d 退出
", id)
            return
        }
    }
}

