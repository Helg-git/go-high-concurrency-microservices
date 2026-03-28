package main

// 安全的做法：创建独立副本
s2 := append([]int(nil), s1[1:3]...) // 深拷贝，互不影响

