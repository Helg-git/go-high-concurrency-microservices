package main

import (
	"os"
	"runtime/pprof"
)

func doWork() {
	// 你的业务逻辑
}

func main() {
	// 创建 CPU profile 文件
	f, _ := os.Create("cpu.prof")
	defer f.Close()

	// 开始采集 CPU 数据
	pprof.StartCPUProfile(f)
	defer pprof.StopCPUProfile()

	// 这里放你要分析的代码
	doWork()

	// 采集 heap 数据
	hf, _ := os.Create("heap.prof")
	defer hf.Close()
	pprof.WriteHeapProfile(hf)
}
