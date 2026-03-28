package main

import "sync"

// 反面例子：每次请求都分配一个大 buffer（走 mheap，全局锁）
func handleRequestBad(data []byte) {
	buf := make([]byte, 0, 1<<20) // 1MB
	_ = buf
	_ = data
}

// 正面例子：用 sync.Pool 复用 buffer
var bufPool = sync.Pool{
	New: func() interface{} { return make([]byte, 0, 1<<20) },
}

func handleRequestGood(data []byte) {
	buf := bufPool.Get().([]byte)  // 从池中取，可能复用已有对象
	defer bufPool.Put(buf)          // 用完归还
	_ = buf
	_ = data
}

func main() {
	handleRequestBad(nil)
	handleRequestGood(nil)
}
