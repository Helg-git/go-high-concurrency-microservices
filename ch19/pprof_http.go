package main

import (
	"net/http"
	_ "net/http/pprof" // 只需要 import，自动注册路由
)

func handleAPI(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("hello"))
}

func main() {
	http.HandleFunc("/api", handleAPI)
	// pprof 默认注册在 /debug/pprof/ 下
	http.ListenAndServe(":8080", nil)
}
