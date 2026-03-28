package main
import (
    "fmt"
)

import "fmt"

// 分页迭代器：封装分页逻辑，调用方只需 for range
func PaginatedQuery(pageSize int) func(yield func(User) bool) {
    return func(yield func(User) bool) {
        page := 1
        for {
            // 模拟数据库分页查询
            users, hasMore := queryDB(page, pageSize)
            for _, u := range users {
                if !yield(u) { // 调用方 break 了，停止查询
                    return
                }
            }
            if !hasMore {
                return // 没有更多数据了
            }
            page++
        }
    }
}

type User struct {
    ID   int
    Name string
}

func queryDB(page, pageSize int) ([]User, bool) {
    // 模拟实现：第一页有 3 条数据，第二页有 2 条，之后没有了
    // 实际项目中这里替换为真实的数据库查询
    if page == 1 {
        return []User{{1, "张三"}, {2, "李四"}, {3, "王五"}}, true
    }
    if page == 2 {
        return []User{{4, "赵六"}, {5, "孙七"}}, false
    }
    return nil, false
}

func main() {
    // 调用方完全不需要知道分页逻辑
    count := 0
    for u := range PaginatedQuery(3) {
        fmt.Printf("ID: %d, Name: %s
", u.ID, u.Name)
        count++
        if count >= 4 {
            break // 只取前 4 条，迭代器会自动停止查询
        }
    }
}

