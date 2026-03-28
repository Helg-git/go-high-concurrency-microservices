package main

// 这个对象不会逃逸，分配在栈上
func sum(a, b int) int {
	result := a + b // result 在栈上
	return result
}

// 这个对象逃逸了，分配在堆上
func escape() *int {
	x := 42
	return &x // x 的地址被返回了，必须分配在堆上
}

// 控制对象的"大小等级"
// 这两个 struct 差了 1 个字节，但可能映射到不同的 span class
type A struct{ x, y, z int64 }          // 24 字节 -> class 3
type B struct{                          // 25 字节 -> class 4（32B）
	x, y, z int64
	flag    bool
}
// B 的每个实例浪费 7 字节，百万个就是 7MB

func main() {
	_ = sum(1, 2)
	_ = escape()
	_ = A{}
	_ = B{}
}
