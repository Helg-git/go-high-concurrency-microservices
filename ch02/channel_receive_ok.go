package main

// 安全的接收方式：用 ok 判断 channel 是否已关闭
val, ok := <-ch
if !ok {
    // channel 已关闭，且缓冲区已空
}

