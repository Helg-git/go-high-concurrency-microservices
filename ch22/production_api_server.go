package ch22

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// ProductionAPIServer 生产级 API 服务骨架
func ProductionAPIServer() {
	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())
	r.Use(CorsMiddleware())
	r.Use(TimingMiddlewareGin())

	api := r.Group("/api/v1")
	api.Use(AuthMiddleware())
	{
		api.GET("/users/:id", getUserName)
		api.POST("/users", createUserName)
	}
	r.Run(":8080")
}

func getUserName(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetString("userID")
	c.JSON(200, gin.H{"id": id, "viewer": userID})
}

func createUserName(c *gin.Context) {
	var req struct {
		Name string `json:"name" binding:"required"`
		Age  int    `json:"age" binding:"gte=0"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(201, gin.H{"id": "67890", "name": req.Name, "age": req.Age})
}

func timeNow() time.Time      { return time.Now() }
func timeSince(t time.Time) time.Duration { return time.Since(t) }
func logPrintf(format string, args ...interface{}) { log.Printf(format, args...) }
