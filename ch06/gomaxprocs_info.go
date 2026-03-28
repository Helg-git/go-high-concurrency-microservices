package main
import (
    "runtime"
)

// 设置为 4（只使用 4 个核心）
runtime.GOMAXPROCS(4)

// 也可以通过环境变量设置
// GOMAXPROCS=4 go run main.go

