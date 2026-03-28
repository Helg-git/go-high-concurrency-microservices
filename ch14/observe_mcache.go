package main

import (
	"fmt"
	"runtime"
	"unsafe"
)

type small struct {
	a int
	b int
}

func main() {
	var m1, m2 runtime.MemStats
	runtime.ReadMemStats(&m1)

	// 分配 10000 个 16B 的对象
	for i := 0; i < 10000; i++ {
		_ = new(small)
	}

	runtime.ReadMemStats(&m2)
	fmt.Printf("堆内存增长: %d KB\n", (m2.HeapAlloc-m1.HeapAlloc)/1024)
	fmt.Printf("堆对象数增长: %d\n", m2.HeapObjects-m1.HeapObjects)
	fmt.Printf("small 结构体大小: %d 字节\n", unsafe.Sizeof(small{}))
}
