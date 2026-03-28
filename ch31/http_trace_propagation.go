package main

import (
	"net/http"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

// HTTPTracePropagation demonstrates auto injection/extraction of trace headers.
func HTTPTracePropagation() {
	client := &http.Client{
		Transport: otelhttp.NewTransport(http.DefaultTransport),
	}
	_ = client.Get("http://payment-service/pay")

	handler := otelhttp.NewHandler(http.HandlerFunc(payHandler), "pay")
	http.Handle("/pay", handler)
}

func payHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("payment processed"))
}
