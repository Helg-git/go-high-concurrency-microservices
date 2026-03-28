package ch22

import "net/http"

// UserHandler 一个简单的用户 Handler，演示结构体实现 Handler 接口
type UserHandler struct{}

func (h *UserHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte(`{"name": "张三", "age": 28}`))
}

func StructHandlerDemo() {
	mux := http.NewServeMux()
	mux.Handle("/user", &UserHandler{})
	http.ListenAndServe(":8080", mux)
}
