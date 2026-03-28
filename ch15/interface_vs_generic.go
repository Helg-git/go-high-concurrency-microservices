package main

import "fmt"

// 差的做法：用 interface{} 传参，参数逃逸
func printValue(v interface{}) {
	fmt.Println(v)
}

// 好的做法：用泛型（Go 1.18+），避免装箱逃逸
func printValueGeneric[T any](v T) {
	fmt.Println(v) // v 可能不逃逸
}

// 不是所有指针都逃逸
func noEscape() int {
	x := 42
	p := &x // p 只在函数内使用，x 不逃逸
	return *p
}

func main() {
	printValue(42)
	printValueGeneric(42)
	fmt.Println(noEscape())
}
