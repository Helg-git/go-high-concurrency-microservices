package main

// 具名返回值：defer 能修改返回值
func f() (result int) {
    defer func() { result++ }() // return 之后把 result 从 0 改成 1
    return 0                       // 实际是 result = 0
}

// 匿名返回值：defer 改不了返回值
func g() int {
    i := 0
    defer func() { i++ }() // 改的是局部变量 i，返回值已经被拷贝走了
    return i                  // return 时已经把 i=0 拷贝到返回值
}
// f() = 1，g() = 0

