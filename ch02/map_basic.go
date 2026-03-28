package main

m := make(map[string]int)
m["hello"] = 1
m["hello"] = 2 // 同一个 key 赋值两次，map 内部做了什么？

