package main
import (
    "runtime"
)

// Go 1.21+ 自动感知 cgroup CPU 限制
// 容器设置 cpu: 2，runtime.NumCPU() 返回 2
// 不需要手动设置 GOMAXPROCS

