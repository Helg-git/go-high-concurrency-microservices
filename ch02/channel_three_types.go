package main

// 无缓冲 channel：发送和接收必须同时就绪，直接交接
ch1 := make(chan int)
// 相当于两个人当面交接——没有货架，人到了才能给

// 有缓冲 channel：缓冲区有空位就能发，有数据就能收
ch2 := make(chan int, 5) // 缓冲区大小 5
// 相当于有个传送带货架，放上去对方有空就来拿

// nil channel：读写都会永久阻塞（常用于 select 取消）
var ch3 chan int
// ch3 <- 1  // 永久阻塞
// <-ch3     // 永久阻塞

