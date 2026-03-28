package main

import (
    "fmt"
    "runtime"
)

func main() {
    // 查看当前 GOMAXPROCS 的值
    fmt.Println("GOMAXPROCS:", runtime.GOMAXPROCS(0))
    // 查看逻辑 CPU 核心数
    fmt.Println("NumCPU:", runtime.NumCPU())
}

