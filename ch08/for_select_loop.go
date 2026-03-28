package main
import (
    "fmt"
)

// 根据条件禁用某个分支
var ch1 chan int
if needListen {
    ch1 = make(chan int)
}

select {
case v := <-ch1:
    // needListen=true 时才会走到这里
    fmt.Println(v)
case <-ch2:
    // 总是可用
    fmt.Println("from ch2")
}

