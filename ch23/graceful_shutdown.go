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

// GracefulShutdown 优雅关闭
func GracefulShutdown(mux http.Handler) {
	srv := &http.Server{Addr: ":8080", Handler: mux}
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s", err)
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
	log.Println("Server exited gracefully")
}

// CheckContainerLimits 容器环境检查（伪代码）
func CheckContainerLimits() {
	// var rLimit syscall.Rlimit
	// syscall.Getrlimit(syscall.RLIMIT_NOFILE, &rLimit)
	// if rLimit.Soft < 65536 {
	//     rLimit.Soft = 65536
	//     rLimit.Hard = min(rLimit.Hard, 65536)
	//     syscall.Setrlimit(syscall.RLIMIT_NOFILE, &rLimit)
	// }
}
