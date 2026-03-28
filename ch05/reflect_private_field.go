package main
import (
    "fmt"
    "unsafe"
)

func main() {
    n := 42
    p := &n

    // 正常用法：通过指针读值
    fmt.Println(*p) // 42

    // unsafe 用法：把指针转成 uintptr（整数地址）
    addr := uintptr(unsafe.Pointer(p))
    fmt.Println("n 的内存地址:", addr)

    // 再转回指针，还能正常用
    p2 := (*int)(unsafe.Pointer(addr))
    *p2 = 100
    fmt.Println(n) // 100
}

