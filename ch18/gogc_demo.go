package main

import (
	"fmt"
	"runtime"
)

func main() {
	// 模拟持续分配内存的场景
	var buf [][]byte
	for i := 0; i < 10; i++ {
		// 每次分配 10MB
		b := make([]byte, 10*1024*1024)
		buf = append(buf, b)
		// 打印当前内存统计
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		fmt.Printf("分配 %d 次 | 堆内存: %d MB | GC 次数: %d\n",
			i+1, m.HeapAlloc/1024/1024, m.NumGC)
	}
}
