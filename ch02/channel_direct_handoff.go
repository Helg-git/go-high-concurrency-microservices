package main
import (
    "fmt"
)

// 体会一下：无缓冲 channel 的直接交接
ch := make(chan int)

go func() {
    ch <- 42 // goroutine A 阻塞在这里，等 B 来接收
}()

val := <-ch // B 来了，A 直接把 42 交给 B，不需要经过缓冲区
fmt.Println(val) // 42

