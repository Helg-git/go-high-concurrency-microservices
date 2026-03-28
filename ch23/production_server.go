package ch23

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// ProductionHTTPServer 生产级 HTTP 服务模板
func ProductionHTTPServer(dataHandler http.Handler) {
	CheckContainerLimits()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/data", http.TimeoutHandler(
		dataHandler, 5*time.Second, "request timeout",
	))
	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
	go func() {
		log.Println("server starting on :8080")
		if err := srv.ListenAndServe(); err != http.ErrServerClosed {
			log.Fatalf("listen error: %v", err)
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	log.Println("shutting down...")
	srv.Shutdown(ctx)
	log.Println("server stopped")
}
