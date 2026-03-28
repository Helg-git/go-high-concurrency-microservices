package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
)

func init() {
	debug.SetGCPercent(200)       // GOGC = 200
	debug.SetMemoryLimit(1 << 30) // GOMEMLIMIT = 1GB
}

func main() {
	fmt.Printf("GOGC: %d\n", debug.SetGCPercent(-1))
	fmt.Printf("GOMEMLIMIT: %d MB\n", runtime.MemLimit/1024/1024)
}
