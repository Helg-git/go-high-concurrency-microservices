package main
import (
    "fmt"
)

for i := 0; i < 100000; i++ {
    go func() {
        fmt.Println("hello")
    }()
}

