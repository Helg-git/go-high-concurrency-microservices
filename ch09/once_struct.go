package main

import (
	"fmt"
	"sync"
)

// Once 的核心：一个 uint32 的标志位 + 一个 Mutex
type Once struct {
	done uint32 // 0 表示未执行，1 表示已执行
	m    Mutex
}
