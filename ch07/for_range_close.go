package main
import (
    "fmt"
)

ch := make(chan int)
close(ch)

v, ok := <-ch
fmt.Println(v, ok) // 0 false — ok 为 false 表示 channel 已关闭

// 配合 for range 使用更优雅
ch2 := make(chan int, 3)
ch2 <- 1
ch2 <- 2
ch2 <- 3
close(ch2)

for v := range ch2 {
    fmt.Println(v) // 1, 2, 3 — channel 关闭后自动退出
}

