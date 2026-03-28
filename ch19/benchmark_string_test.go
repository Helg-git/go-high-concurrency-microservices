package main

import (
	"fmt"
	"strings"
	"testing"
)

// 拼接字符串：+ 运算符
func BenchmarkConcatPlus(b *testing.B) {
	b.ResetTimer() // 排除初始化时间
	for i := 0; i < b.N; i++ {
		s := "hello" + " " + "world"
		_ = s
	}
}

// 拼接字符串：strings.Builder
func BenchmarkConcatBuilder(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var sb strings.Builder
		sb.WriteString("hello")
		sb.WriteString(" ")
		sb.WriteString("world")
		_ = sb.String()
	}
}

// 拼接字符串：fmt.Sprintf
func BenchmarkConcatSprintf(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s := fmt.Sprintf("%s %s", "hello", "world")
		_ = s
	}
}
