package main

import (
	"strings"
	"testing"
)

func BenchmarkStringConcat(b *testing.B) {
	b.ReportAllocs() // 开启内存分配统计

	// 用 b.ResetTimer() 排除初始化时间
	data := []string{"hello", "world", "go"}
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_ = strings.Join(data, ",")
	}
}

// 运行：go test -bench=. -benchmem -count=3
// 输出：
// BenchmarkStringConcat-8    5000000    230 ns/op    48 B/op    1 allocs/op
// 解读：每次操作 230 纳秒，分配 48 字节，1 次分配
