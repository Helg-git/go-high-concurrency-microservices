package main

var ch chan int // 零值是 nil

ch <- 1    // 永久阻塞
v := <-ch  // 永久阻塞

