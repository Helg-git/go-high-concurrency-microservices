package main

// main.go
package main

import (
    "fmt"
    "github.com/gin-gonic/gin" // 一个流行的 HTTP 框架
)

func main() {
    r := gin.Default()
    r.GET("/", func(c *gin.Context) {
        c.JSON(200, gin.H{"message": "Hello, Go!"})
    })
    r.Run(":8080")
}

