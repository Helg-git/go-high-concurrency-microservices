package main

import (
	"fmt"
	"log/slog"
	"os"
)

// Version is injected at build time via -ldflags.
var version = "dev"
var buildTime = "unknown"

// PrintVersion prints the server version and build time.
func PrintVersion() {
	slog.Info("starting server",
		"version", version,
		"build_time", buildTime,
	)
}

// SlogBasicDemo demonstrates basic slog usage.
func SlogBasicDemo() {
	// Create JSON format logger, output to stdout
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// Structured logging with automatic timestamp, level, message and custom fields
	slog.Info("user login",
		"user_id", 10042,
		"ip", "192.168.1.100",
		"method", "password",
	)
}

// SlogLevelDemo demonstrates different log levels.
func SlogLevelsDemo() {
	// DEBUG: for development, usually disabled in production
	slog.Debug("cache hit", "key", "user:10042")

	// INFO: record normal business flow
	slog.Info("order created", "order_id", "ORD-20240315-001", "amount", 99.9)

	// WARN: abnormal but doesn't affect main flow
	slog.Warn("retrying request", "url", "/api/payment", "attempt", 3, "max_retries", 5)

	// ERROR: needs human intervention
	slog.Error("payment failed",
		"order_id", "ORD-20240315-001",
		"provider", "stripe",
	)
}

// CmdServerMain shows the cmd/server/main.go pattern.
func CmdServerMain() {
	// 1. Load config
	cfg, err := LoadConfig("configs/config.yaml")
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	// 2. Create and start service
	PrintVersion()
	fmt.Printf("config loaded: %+v\n", cfg)
}

// LoadConfig simulates config loading.
func LoadConfig(path string) (map[string]string, error) {
	return map[string]string{"port": "8080"}, nil
}
