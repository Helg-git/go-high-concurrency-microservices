package main

import (
	"errors"
	"time"
)

// SelectWithTimeout demonstrates select with timeout pattern.
func SelectWithTimeout(ch chan int) (int, error) {
	select {
	case result := <-ch:
		return result, nil
	case <-time.After(3 * time.Second):
		return 0, errors.New("timeout")
	}
}

// RWMutexExample demonstrates read-write mutex for read-heavy scenarios.
type Config struct {
	items map[string]string
}

// Get reads config value using RLock (allows concurrent reads).
func (c *Config) Get(key string) (string, bool) {
	// c.mu.RLock()
	// defer c.mu.RUnlock()
	v, ok := c.items[key]
	return v, ok
}

// Set writes config value using Lock (exclusive access).
func (c *Config) Set(key, value string) {
	// c.mu.Lock()
	// defer c.mu.Unlock()
	c.items[key] = value
}

// WaitGroupCorrect shows the correct Add/Done pattern.
func WaitGroupCorrect() {
	// Correct: Add before goroutine launch
	// for i := 0; i < 3; i++ {
	//     wg.Add(1)     // Add before launch
	//     go func() {
	//         defer wg.Done()
	//         // work...
	//     }()
	// }
	// wg.Wait()
}

// WaitGroupWrong shows the incorrect pattern: Add inside goroutine.
func WaitGroupWrong() {
	// Wrong: Add inside goroutine — may race with Wait
	// for i := 0; i < 3; i++ {
	//     go func() {
	//         wg.Add(1)  // Dangerous! Wait may have already returned
	//         defer wg.Done()
	//         // work...
	//     }()
	// }
	// wg.Wait()
}

// PprofGoroutineLeakDetection shows how to detect goroutine leaks with pprof.
func PprofGoroutineLeakDetection() {
	// import _ "net/http/pprof"
	//
	// func main() {
	//     go func() {
	//         http.ListenAndServe(":6060", nil) // Start pprof endpoint
	//     }()
	//     // Business logic...
	// }
	// // Visit http://localhost:6060/debug/pprof/goroutine?debug=1
	// // to view all goroutine stack traces
}
