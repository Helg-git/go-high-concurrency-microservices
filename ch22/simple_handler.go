package ch22

import "net/http"

// SimpleHandler 最简单的 HTTP Handler
func SimpleHandler() {
	http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("hello"))
	})
	http.ListenAndServe(":8080", nil)
}
