package main

import (
	"net/http"
	"sync"
)

type RequestCtx struct {
	UserID  int64
	Token   string
	Payload []byte
	RespBuf []byte
}

var ctxPool = sync.Pool{
	New: func() interface{} {
		return &RequestCtx{
			Payload: make([]byte, 0, 1024),
			RespBuf: make([]byte, 0, 4096),
		}
	},
}

func handler(w http.ResponseWriter, r *http.Request) {
	ctx := ctxPool.Get().(*RequestCtx)
	defer func() {
		// 归还前彻底重置所有字段
		ctx.UserID = 0
		ctx.Token = ""
		ctx.Payload = ctx.Payload[:0]
		ctx.RespBuf = ctx.RespBuf[:0]
		ctxPool.Put(ctx)
	}()

	// ctx.UserID = parseUserID(r)
	// processRequest(ctx)
	w.Write(ctx.RespBuf)
}

func main() {
	http.HandleFunc("/api", handler)
	_ = http.ListenAndServe(":8080", nil)
}
