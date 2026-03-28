package main

import "unsafe"

// string -> []byte，零拷贝（共享底层内存）
func StringToBytes(s string) []byte {
	return unsafe.Slice(unsafe.StringData(s), len(s))
}

// []byte -> string，零拷贝（共享底层内存）
func BytesToString(b []byte) string {
	return unsafe.String(unsafe.SliceData(b), len(b))
}

func main() {
	s := "hello world"
	b := StringToBytes(s)       // 零拷贝
	s2 := BytesToString(b)      // 零拷贝
	_ = s2
	_ = b
	// 注意：修改 b 会影响 s 的值！
}
