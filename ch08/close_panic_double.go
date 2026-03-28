package main

ch := make(chan int, 1)
close(ch)
close(ch) // panic: close of closed channel

