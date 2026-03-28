package main

import "fmt"

// 这个函数返回的指针指向堆内存
func newInt() *int {
	v := 42         // v 逃逸到堆上
	return &v       // 因为返回了 v 的地址
}

// 这个函数的 v 留在栈上，零分配
func add(a, b int) int {
	v := a + b      // v 留在栈上
	return v        // 返回的是值，不是指针
}

func main() {
	p := newInt()
	fmt.Printf("newInt() = %d\n", *p)
	fmt.Printf("add(1, 2) = %d\n", add(1, 2))
}
