package main

ch := make(chan int, 1)
ch <- 1
close(ch)
ch <- 2 // panic: send on closed channel

