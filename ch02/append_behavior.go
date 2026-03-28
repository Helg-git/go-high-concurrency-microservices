package main

s := make([]int, 3, 5) // len=3, cap=5
s = append(s, 4)        // cap 够，直接写入 s[3]，len 变成 4
s = append(s, 5)        // cap 够，直接写入 s[4]，len 变成 5
s = append(s, 6)        // cap 不够了！触发扩容

