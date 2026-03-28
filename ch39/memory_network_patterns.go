package main

// EscapeAnalysis demonstrates common escape analysis scenarios.
func EscapeAnalysis() {
	// Scenario 1: Returning a pointer to a local variable → escapes
	// func newInt() *int {
	//     v := 42
	//     return &v // v escapes to heap because stack frame is reclaimed
	// }

	// Scenario 2: Interface type assignment → may escape
	// func process(v any) {} // any is interface{}
	// func main() {
	//     i := 42
	//     process(i) // i may escape because it's passed to interface{}
	// }

	// Scenario 3: Closure capture → escapes
	// func counter() func() int {
	//     count := 0
	//     return func() int { // count captured by closure
	//         count++
	//         return count
	//     }
	// }

	// Scenario 4: Stack space insufficient → escapes
	// func bigSlice() {
	//     s := make([]int, 1<<20) // 8MB, exceeds stack limit
	//     _ = s
	// }
}

// GCTuning demonstrates GC parameter tuning.
func GCTuning() {
	// GOGC: controls GC trigger frequency, default 100
	// Meaning: last GC存活堆 = X, trigger next GC when heap grows to 2X
	// Increase → less frequent GC, higher memory usage
	// Decrease → more frequent GC, lower memory usage
	// Example: set to 200 → trigger at 3X
	// runtime.GOGC = 200

	// GOMEMLIMIT: Go 1.19+, sets memory hard limit (soft limit)
	// When memory approaches this value, GC triggers more aggressively
	// Suitable for memory-sensitive scenarios (K8s containers with limits)
	// Example: limit process to 1GB max
	// runtime.GOMEMLIMIT = 1 << 30
}

// DistributedLockBasic shows Redis distributed lock implementation.
func DistributedLockBasic() {
	// tryLock: SET key value NX PX timeout
	// NX: only set if key doesn't exist (mutual exclusion)
	// PX: set expiry time (prevent deadlock)

	// unlock: Lua script ensures "check + delete" atomicity
	// Prevents accidentally deleting someone else's lock
	// script := `
	//     if redis.call("get", KEYS[1]) == ARGV[1] then
	//         return redis.call("del", KEYS[1])
	//     else
	//         return 0
	//     end
	// `
}

// RateLimiterExample shows using golang.org/x/time/rate token bucket.
func RateLimiterExample() {
	// import "golang.org/x/time/rate"
	//
	// limiter := rate.NewLimiter(100, 20) // 100/s, bucket capacity 20
	// if !limiter.Allow() {
	//     // Rate limited
	// }
}

// CacheThreeProblems shows solutions for cache penetration, breakdown, avalanche.
func CacheThreeProblems() {
	// Penetration: querying non-existent data
	// Solution: Bloom filter + cache empty values (short TTL)

	// Breakdown: hot key expires
	// Solution: Mutex lock (setnx) + logical expiry (background async refresh)

	// Avalanche: massive keys expire simultaneously
	// Solution: Add random offset to TTL + multi-level cache (local + Redis)
}

// HTTPOptimization shows server optimization for production.
func HTTPOptimization() {
	// srv := &http.Server{
	//     Addr:              ":8080",
	//     ReadTimeout:       5 * time.Second,  // Read timeout, prevent slow clients
	//     WriteTimeout:      10 * time.Second, // Write timeout, prevent slow responses
	//     IdleTimeout:       120 * time.Second,// Idle timeout, reclaim connections
	//     ReadHeaderTimeout: 2 * time.Second,  // Read header timeout
	//     MaxHeaderBytes:    1 << 20,          // 1MB header limit
	// }
}
