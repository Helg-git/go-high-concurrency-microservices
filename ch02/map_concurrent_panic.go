package main

m := make(map[int]int)
go func() {
    m[1] = 1 // 写
}()
go func() {
    _ = m[1] // 读
}()
// fatal error: concurrent map read and map write

