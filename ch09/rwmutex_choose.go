package main
import (
    "bytes"
    "net/http"
    "sync"
)

// 场景：HTTP 服务处理请求时复用 buffer
var bufPool = sync.Pool{
    New: func() any {
        return bytes.NewBuffer(make([]byte, 0, 4096))
    },
}

func handleRequest(w http.ResponseWriter, r *http.Request) {
    buf := bufPool.Get().(*bytes.Buffer)
    buf.Reset() // 每次使用前必须清空

    // 使用 buffer 处理请求...
    buf.WriteString("response data")

    bufPool.Put(buf) // 用完放回
}

