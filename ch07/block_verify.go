package main
import (
    "fmt"
    "time"
)

// 验证：阻塞的 G 被唤醒后才能继续执行
func main() {
    ch := make(chan int, 1)
    ch <- 1       // 缓冲区满前这步不阻塞

    go func() {
        time.Sleep(200 * time.Millisecond)
        <-ch // 200ms 后才接收，发送者在此之前阻塞
        fmt.Println("G2 取走了一个元素")
    }()

    ch <- 2       // 缓冲区满了，G1（main）阻塞在这里
    fmt.Println("main 的发送操作返回了")

    time.Sleep(500 * time.Millisecond)
}
// 输出：
// G2 取走了一个元素
// main 的发送操作返回了

