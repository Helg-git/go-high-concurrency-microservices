package main
import (
    "fmt"
    "time"
)

func readWithTimeout(ch <-chan int, timeout time.Duration) (int, error) {
    timer := time.NewTimer(timeout)
    defer timer.Stop() // 不管走哪个分支都释放

    select {
    case v := <-ch:
        return v, nil
    case <-timer.C:
        return 0, fmt.Errorf("读取超时")
    }
}

