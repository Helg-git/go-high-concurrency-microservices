package main
import (
    "fmt"
)

// 模式一：多 channel 监听
select {
case msg := <-ch1:
    handle(msg)
case msg := <-ch2:
    handle(msg)
case <-done:
    return // 收到退出信号
}

// 模式二：非阻塞读取（配合 default）
select {
case v := <-ch:
    fmt.Println(v)
default:
    fmt.Println("channel 没数据，先干别的")
}

// 模式三：非阻塞发送
select {
case ch <- v:
    fmt.Println("发送成功")
default:
    fmt.Println("channel 满了，先缓存")
}

