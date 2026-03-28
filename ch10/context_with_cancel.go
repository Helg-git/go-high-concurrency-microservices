package main
import (
    "context"
)

ctx := context.Background() // 主 Goroutine 的根 Context
ctx := context.TODO()       // 不确定用什么时先占位

