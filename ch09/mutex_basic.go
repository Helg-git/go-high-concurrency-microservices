package main
import (
    "sync"
)

var mu sync.Mutex
mu.Lock()
counter++
mu.Unlock()

