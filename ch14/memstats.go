package main

import (
	"fmt"
	"runtime"
)

func main() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	fmt.Printf("堆上对象总数: %d\n", m.HeapObjects)
	fmt.Printf("已分配的堆内存: %d KB\n", m.HeapAlloc/1024)
	fmt.Printf("从系统申请的内存: %d KB\n", m.Sys/1024)
	fmt.Printf("下次 GC 的阈值: %d KB\n", m.NextGC/1024)
}
