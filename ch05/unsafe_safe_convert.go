package main
import (
    "runtime"
    "unsafe"
)

func badExample() {
    x := []int{1, 2, 3}
    // 把切片数据指针转成 uintptr
    ptr := uintptr(unsafe.Pointer(&x[0]))
    // 这中间如果 GC 触发了，x 可能被回收
    // 后面再用 ptr 就是无效地址
    runtime.GC() // 模拟 GC
    _ = (*int)(unsafe.Pointer(ptr)) // 悬垂指针！
}

