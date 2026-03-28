package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
)

func main() {
	// 设置内存上限为 1800MB
	debug.SetMemoryLimit(1800 * 1024 * 1024)

	// 设置 GOGC
	old := debug.SetGCPercent(200)
	fmt.Printf("GOGC 从 %d 改为 200\n", old)

	// 验证设置
	fmt.Printf("当前 GOMEMLIMIT: %d MB\n", runtime.MemLimit/1024/1024)
	fmt.Printf("当前 GOGC: %d\n", debug.SetGCPercent(-1))

	// 业务逻辑...
	// runGateway()
}
