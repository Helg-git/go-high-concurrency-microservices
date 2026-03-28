package main

import (
	"fmt"
	"testing"
)

func process(data []byte) int {
	sum := 0
	for _, v := range data {
		sum += int(v)
	}
	return sum
}

func BenchmarkAllocation(b *testing.B) {
	b.ReportAllocs() // 报告内存分配统计

	for i := 0; i < b.N; i++ {
		// 模拟业务逻辑：分配一个临时对象
		data := make([]byte, 256)
		_ = process(data)
	}
}

func main() {
	result := testing.Benchmark(BenchmarkAllocation)
	fmt.Printf("耗时: %v\n", result.NsPerOp())
	fmt.Printf("每次分配: %.0f B/op\n", result.AllocedBytesPerOp())
	fmt.Printf("每次分配次数: %.0f 次/op\n", result.MemAllocsPerOp())
}
