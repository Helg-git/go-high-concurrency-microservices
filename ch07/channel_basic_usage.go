package main
import (
    "fmt"
)

ch := make(chan int, 10)
for i := 0; i < 10; i++ {
    ch <- i // 满了吗？会阻塞吗？
}
close(ch)
for v := range ch {
    fmt.Println(v)
}

