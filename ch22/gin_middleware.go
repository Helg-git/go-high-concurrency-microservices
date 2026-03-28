package ch22

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

// AuthMiddleware Gin 鉴权中间件
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			c.AbortWithStatusJSON(401, gin.H{"error": "未登录"})
			return
		}
		c.Set("userID", "12345")
		c.Next()
	}
}

// CorsMiddleware CORS 中间件
func CorsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE")
		c.Next()
	}
}

// TimingMiddlewareGin 耗时统计中间件（Gin 版）
func TimingMiddlewareGin() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := timeNow()
		c.Next()
		logPrintf("%s %s → %v", c.Request.Method, c.Request.URL.Path, timeSince(start))
	}
}

func timeNow() interface{}     { return nil }
func timeSince(interface{}) interface{} { return nil }
func logPrintf(string, ...interface{}) {}
