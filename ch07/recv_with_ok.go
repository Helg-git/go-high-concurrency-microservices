package main

ch := make(chan int, 1)
ch <- 42
close(ch)

v1 := <-ch // v1 = 42（缓冲区的数据）
v2 := <-ch // v2 = 0（零值，因为 channel 已关闭且为空）

