package main

import (
	"fmt"
	"sync"
)

var pool = sync.Pool{
	New: func() interface{} {
		fmt.Println("New 被调用了 - 池子是空的")
		return make([]byte, 0, 256)
	},
}

func main() {
	// 第一次 Get：池子空，调 New
	obj1 := pool.Get().([]byte)
	fmt.Printf("obj1 cap=%d\n", cap(obj1)) // cap=256

	// 用完放回
	pool.Put(obj1)

	// 第二次 Get：池子有对象，直接复用，New 不会被调用
	obj2 := pool.Get().([]byte)
	fmt.Printf("obj2 cap=%d\n", cap(obj2)) // cap=256，同一个对象
}
