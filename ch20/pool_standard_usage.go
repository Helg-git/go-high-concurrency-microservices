package main

import (
	"bytes"
	"sync"
)

// sync.Pool 标准用法：复用 bytes.Buffer 减少内存分配
var bufPool = sync.Pool{
	New: func() interface{} {
		return new(bytes.Buffer) // Pool 空时创建新对象
	},
}

func handleRequest(data []byte) string {
	buf := bufPool.Get().(*bytes.Buffer)
	buf.Reset()               // 用前重置
	defer bufPool.Put(buf)    // 用完放回

	buf.Write(data)
	return buf.String()
}

func main() {
	result := handleRequest([]byte("hello"))
	_ = result
}
