package main

import (
	"fmt"
	"runtime"
	"time"
)

func main() {
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)

	fmt.Printf("GC 次数: %d\n", stats.NumGC)
	fmt.Printf("当前堆大小: %d KB\n", stats.HeapAlloc/1024)
	fmt.Printf("下次 GC 触发阈值: %d KB\n", stats.NextGC/1024)
	fmt.Println("---")

	// 分配大量对象，观察 GC 触发
	start := time.Now()
	for i := 0; i < 100000; i++ {
		_ = make([]byte, 1024) // 每次分配 1KB
	}
	elapsed := time.Since(start)

	runtime.ReadMemStats(&stats)
	fmt.Printf("分配耗时: %v\n", elapsed)
	fmt.Printf("分配后 GC 次数: %d\n", stats.NumGC)
	fmt.Printf("当前堆大小: %d KB\n", stats.HeapAlloc/1024)
	fmt.Printf("GC 累计暂停时间: %d us\n", stats.PauseTotalNs/1000)
}
