package ch22

import "github.com/gin-gonic/gin"

// GinQuickStart 五分钟上手 Gin
func GinQuickStart() {
	r := gin.Default()
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})
	r.Run(":8080")
}

// GinRouterDemo Gin 路由增强
func GinRouterDemo() {
	r := gin.Default()
	r.GET("/user/:id", func(c *gin.Context) {
		id := c.Param("id")
		c.JSON(200, gin.H{"id": id})
	})
	r.GET("/search", func(c *gin.Context) {
		q := c.Query("keyword")
		page := c.DefaultQuery("page", "1")
		c.JSON(200, gin.H{"keyword": q, "page": page})
	})
	api := r.Group("/api/v1")
	api.Use(AuthMiddleware())
	{
		api.GET("/users", listUsers)
		api.POST("/users", createUser)
		api.GET("/users/:id", getUser)
	}
}

func listUsers(c *gin.Context)     { c.JSON(200, gin.H{}) }
func createUser(c *gin.Context)    { c.JSON(201, gin.H{}) }
func getUser(c *gin.Context)       { c.JSON(200, gin.H{}) }
