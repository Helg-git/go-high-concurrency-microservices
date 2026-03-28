package main

ch := make(chan int, 1)
ch <- 42
close(ch)

// 违反铁律一：向已关闭的 channel 发送
ch <- 10 // panic: send on closed channel

