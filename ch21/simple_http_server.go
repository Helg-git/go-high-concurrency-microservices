package ch21

import "net/http"

// SimpleHTTPServer 三行代码启动一个 HTTP 服务
func SimpleHTTPServer() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("hello"))
	})
	http.ListenAndServe(":8080", nil)
}
