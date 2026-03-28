package main

import (
	_ "net/http/pprof"
)

func main() {
	// 在 HTTP 服务中引入 pprof（仅开发/测试环境）
	// pprof 默认注册在 /debug/pprof/ 下
	// 查看 CPU profile：go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30
	// 查看堆内存：   go tool pprof http://localhost:6060/debug/pprof/heap
	// 查看 goroutine：go tool pprof http://localhost:6060/debug/pprof/goroutine
	go func() {
		_ = http.ListenAndServe(":6060", nil)
	}()
}
