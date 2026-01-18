package main

import (
	"net/http"
	"net/http/pprof"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// pprof endpoints
	r.GET("/debug/pprof/*any", gin.WrapH(http.DefaultServeMux))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "running"})
	})

	r.Run(":8080")
}
