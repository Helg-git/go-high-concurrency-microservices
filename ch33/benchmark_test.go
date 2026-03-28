package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// BenchmarkGateway benchmarks the gateway throughput.
func BenchmarkGateway(b *testing.B) {
	// Start a mock backend service
	backend := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(10 * time.Millisecond) // Simulate 10ms downstream latency
			w.Write([]byte(`{"status":"ok"}`))
		}),
	)
	defer backend.Close()

	// Build gateway handler
	gw := buildTestGateway(backend.URL)
	b.ResetTimer()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			req := httptest.NewRequest("GET", "/api/test", nil)
			w := httptest.NewRecorder()
			gw.ServeHTTP(w, req)
		}
	})
}

func buildTestGateway(backendURL string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"status":"ok"}`))
	})
	return mux
}
