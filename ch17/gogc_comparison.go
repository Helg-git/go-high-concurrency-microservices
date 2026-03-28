package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"time"
)

func allocatePressure() {
	// 模拟高频分配场景
	for i := 0; i < 1000000; i++ {
		_ = make([]byte, 128)
	}
}

func main() {
	configs := []struct {
		name     string
		gc       int
		memLimit int64
	}{
		{"GOGC=100（默认）", 100, 0},
		{"GOGC=50（更激进）", 50, 0},
		{"GOGC=200（更宽松）", 200, 0},
	}

	for _, cfg := range configs {
		// 重置 GC 统计
		debug.SetGCPercent(cfg.gc)
		debug.SetMemoryLimit(cfg.memLimit)

		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)

		start := time.Now()
		allocatePressure()
		elapsed := time.Since(start)

		runtime.ReadMemStats(&after)
		fmt.Printf("[%s] 耗时: %v, GC次数: %d, 峰值堆: %d KB\n",
			cfg.name, elapsed,
			after.NumGC-before.NumGC,
			after.HeapAlloc/1024)
	}
}
