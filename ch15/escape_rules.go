package main

// 闭包捕获变量
func counter() func() int {
	count := 0            // count 逃逸到堆上
	return func() int {   // 闭包捕获了 count
		count++
		return count
	}
}

// 接口类型赋值导致逃逸
func process(val interface{}) {
	_ = val
}

func demo() {
	x := 42
	process(x) // x 逃逸到堆上
}

// 栈空间不足导致逃逸
func bigData() {
	data := make([]byte, 8*1024*1024) // 8MB，逃逸到堆上
	_ = data
}

// 动态大小不确定导致逃逸
func dynamicSlice(n int) []int {
	s := make([]int, n) // n 运行时才知，逃逸
	return s
}

func main() {
	f := counter()
	fmt.Println(f()) // 1
	fmt.Println(f()) // 2
	fmt.Println(f()) // 3

	demo()
	bigData()
	_ = dynamicSlice(10)
}
