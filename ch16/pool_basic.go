package main

import (
	"fmt"
	"sync"
)

// 定义一个全局的对象池
var bufPool = sync.Pool{
	New: func() interface{} {
		// 池子空时，调用 New 创建新对象
		buf := make([]byte, 0, 1024)
		return &buf
	},
}

func main() {
	// Get：从池子取对象，池子为空则自动调 New
	buf := bufPool.Get().(*[]byte)

	// 使用对象
	*buf = append(*buf, []byte("hello, sync.Pool")...)
	fmt.Println(string(*buf)) // 输出: hello, sync.Pool

	// 放回池子前重置状态
	*buf = (*buf)[:0] // 清空内容，保留底层数组
	bufPool.Put(buf)
}
