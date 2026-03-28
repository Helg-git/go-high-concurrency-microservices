package main
import (
    "fmt"
)

// select 随机选择就绪的 case
func main() {
    ch1 := make(chan int, 1)
    ch2 := make(chan int, 1)
    ch1 <- 1
    ch2 <- 2

    // 两个 case 都就绪，随机选一个
    select {
    case v := <-ch1:
        fmt.Println("从 ch1 收到:", v)
    case v := <-ch2:
        fmt.Println("从 ch2 收到:", v)
    }
}
// 多次运行，可能输出"从 ch1 收到: 1"，也可能输出"从 ch2 收到: 2"

