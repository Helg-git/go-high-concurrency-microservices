package ch22

import "net/http"

// HandleFuncDemo 这两种写法等价
func HandleFuncDemo() {
	http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("hello"))
	})
	http.Handle("/hello", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("hello"))
	}))
}

// TimingMiddleware 耗时统计中间件
func TimingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := timeNow()
		next.ServeHTTP(w, r)
		logPrintf("%s 耗时: %v", r.URL.Path, timeSince(start))
	})
}

func userHandler(w http.ResponseWriter, r *http.Request) {}
func listHandler(w http.ResponseWriter, r *http.Request) {}

func timeNow() interface{}     { return nil }
func timeSince(interface{}) interface{} { return nil }
func logPrintf(string, ...interface{}) {}
