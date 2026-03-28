package main
import (
    "fmt"
    "sync"
)

func main() {
    ch := make(chan int, 10)
    var wg sync.WaitGroup

    // 3 个生产者
    for i := 0; i < 3; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            for j := 0; j < 5; j++ {
                ch <- id*10 + j // 每个生产者发 5 个数据
            }
        }(i)
    }

    // 领班：等所有厨师做完，再关门
    go func() {
        wg.Wait()
        close(ch)
    }()

    // 消费者：range 自动退出
    for v := range ch {
        fmt.Println(v)
    }
    fmt.Println("done")
}

