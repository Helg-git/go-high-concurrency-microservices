package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var mu sync.RWMutex
	m := make(map[string]int)
	for i := 0; i < 100; i++ {
		go func(id int) {
			mu.Lock()
			m[fmt.Sprintf("key-%d", id)] = id
			mu.Unlock()
		}(i)
	}
	for i := 0; i < 100; i++ {
		go func(id int) {
			mu.RLock()
			_ = m[fmt.Sprintf("key-%d", id)]
			mu.RUnlock()
		}(i)
	}
	time.Sleep(time.Second)
}
