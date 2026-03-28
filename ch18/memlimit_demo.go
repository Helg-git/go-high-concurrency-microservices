package main

import (
	"fmt"
	"runtime"
	"time"
)

func allocate() {
	// 持续分配，模拟内存压力
	var buf [][]byte
	for i := 0; i < 100; i++ {
		buf = append(buf, make([]byte, 5*1024*1024)) // 每次 5MB
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		fmt.Printf("[%s] 堆: %d MB | Sys: %d MB | GC: %d\n",
			time.Now().Format("15:04:05"),
			m.HeapAlloc/1024/1024,
			m.Sys/1024/1024,
			m.NumGC)
		time.Sleep(100 * time.Millisecond)
	}
}

func main() {
	fmt.Printf("GOMEMLIMIT = %v\n", runtime.MemLimit)
	// 设置内存上限 512MB 运行：
	// GOMEMLIMIT=512MiB go run gc_memlimit_demo.go
	allocate()
}
