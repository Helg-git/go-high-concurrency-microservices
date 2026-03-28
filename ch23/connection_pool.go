package ch23

import (
	"net"
	"net/http"
	"time"
)

// CustomTransport 自定义 Transport，控制连接池和超时
func CustomTransport() {
	transport := &http.Transport{
		MaxIdleConnsPerHost: 100,
		MaxIdleConns:        1000,
		IdleConnTimeout:     90 * time.Second,
		TLSHandshakeTimeout: 10 * time.Second,
		MaxConnsPerHost:     200,
		DialContext: (&net.Dialer{
			Timeout:   5 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
	}
	client := &http.Client{Transport: transport, Timeout: 30 * time.Second}
	_ = client
}

// ProductionTransport 生产级 Transport
func ProductionTransport() *http.Client {
	transport := &http.Transport{
		MaxIdleConnsPerHost: 100,
		MaxIdleConns:        1000,
		IdleConnTimeout:     90 * time.Second,
		TLSHandshakeTimeout: 10 * time.Second,
		MaxConnsPerHost:     200,
		DialContext: (&net.Dialer{
			Timeout:   5 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
	}
	return &http.Client{Transport: transport, Timeout: 30 * time.Second}
}
