package main
import (
    "fmt"
    "unsafe"
)

// 相对安全：转换在同一表达式内完成
p := (*int)(unsafe.Pointer(uintptr(unsafe.Pointer(&x[0])) + unsafe.Sizeof(x[0])))
fmt.Println(*p) // 相对安全：因为 GC 能追踪整个表达式链

