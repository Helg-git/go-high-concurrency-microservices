package main

import (
    "encoding/json/v2"
    "fmt"
)

type Order struct {
    ID     int     `json:"id"`
    Amount float64 `json:"amount"`
}

func main() {
    badJSON := `{"id": 1, "amount": "free"}`
    var order Order
    err := json.Unmarshal([]byte(badJSON), &order)
    // v2 错误信息更精确：
    // json: cannot unmarshal "free" into Go value of type float64 (at .amount)
    fmt.Println(err)
}

