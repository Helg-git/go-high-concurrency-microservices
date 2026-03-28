package main
import (
    "bytes"
    "sync"
)

var bufPool = sync.Pool{
    New: func() any {
        // Pool 为空时，调用 New 创建新对象
        return new(bytes.Buffer)
    },
}

func processData(data []byte) {
    buf := bufPool.Get().(*bytes.Buffer)
    buf.Reset() // 清空复用的 buffer
    buf.Write(data)
    // 使用 buf...
    bufPool.Put(buf) // 用完放回池子
}

