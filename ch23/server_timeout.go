package ch23

import (
	"net/http"
	"time"
)

// TimeoutServerConfig 正确设置超时
func TimeoutServerConfig(mux http.Handler) {
	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	_ = srv
}

// TimeoutHandlerDemo 对特定接口做更精细的超时控制
func TimeoutHandlerDemo(uploadHandler http.Handler) {
	mux := http.NewServeMux()
	mux.HandleFunc("/upload", http.TimeoutHandler(
		uploadHandler, 10*time.Second, "upload timeout",
	))
	_ = mux
}
