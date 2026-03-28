package main

import (
	"fmt"
	"sync"
	"time"
)

var once sync.Once
var instance *Config

type Config struct {
	MaxConn int
	Timeout time.Duration
}

func GetConfig() *Config {
	once.Do(func() {
		instance = &Config{
			MaxConn: 100,
			Timeout: 30 * time.Second,
		}
	})
	return instance
}

func main() {
	cfg := GetConfig()
	fmt.Printf("MaxConn: %d, Timeout: %v\n", cfg.MaxConn, cfg.Timeout)
}
