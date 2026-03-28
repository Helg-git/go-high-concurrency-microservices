package main

import (
    "fmt"
    "time"
)

func main() {
    // 死循环 Goroutine
    go func() {
        for {
            // Go 1.14+ 即使是死循环，也会被信号抢占
        }
    }()

    // 在 1.14 之前可能永远执行不到
    go func() {
        for i := 0; i < 3; i++ {
            fmt.Println("I'm alive!", i)
            time.Sleep(time.Second)
        }
    }()

    time.Sleep(5 * time.Second)
}

