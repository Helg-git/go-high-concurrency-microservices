package main
import (
    "fmt"
)

// 有缓冲：发送方不需要等接收方
func main() {
    ch := make(chan int, 3) // 缓冲区大小为 3

    // 没有任何接收方，也不会阻塞
    ch <- 1
    ch <- 2
    ch <- 3
    fmt.Println("发送完成，没有接收方也不会卡")

    // 第 4 个才会阻塞（因为缓冲满了）
    // ch <- 4 // 取消注释后这里会死锁

    fmt.Println(<-ch) // 1
    fmt.Println(<-ch) // 2
}

