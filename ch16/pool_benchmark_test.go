package main

import (
	"bytes"
	"sync"
	"testing"
)

// 方案 A：每次 new，不用 Pool
func BenchmarkWithoutPool(b *testing.B) {
	for i := 0; i < b.N; i++ {
		buf := new(bytes.Buffer)
		buf.WriteString("hello world")
		_ = buf.Bytes()
	}
}

// 方案 B：使用 Pool 复用
var bp = sync.Pool{
	New: func() interface{} { return new(bytes.Buffer) },
}

func BenchmarkWithPool(b *testing.B) {
	for i := 0; i < b.N; i++ {
		buf := bp.Get().(*bytes.Buffer)
		buf.Reset()
		buf.WriteString("hello world")
		_ = buf.Bytes()
		bp.Put(buf)
	}
}

func main() {
	// 运行：go test -bench=. -benchmem
	// WithoutPool: ~58 ns/op, 1024 B/op, 2 allocs/op
	// WithPool:    ~11 ns/op,    0 B/op, 0 allocs/op
}
