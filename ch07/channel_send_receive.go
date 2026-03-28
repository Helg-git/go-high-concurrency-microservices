package main

ch := make(chan int) // 无缓冲
go func() {
    ch <- 1
}()
val := <-ch

