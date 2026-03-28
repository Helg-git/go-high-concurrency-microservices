package main
import (
    "net/http"
)

func handleRequest(w http.ResponseWriter, r *http.Request) {
    // 启动三个 Goroutine 并发查询
    go queryUser(r.URL.Query().Get("user_id"))
    go queryOrders(r.URL.Query().Get("user_id"))
    go queryProfile(r.URL.Query().Get("user_id"))
}

