package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" {
			c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
			c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
			c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		}

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

func changeConfig(c *gin.Context) {
	var params map[string]interface{}
	if err := c.BindJSON(&params); err != nil {
		c.JSON(400, gin.H{"error": "Invalid JSON, could not parse"})
		return
	}

	var dataToString string

	for key, value := range params {
		dataToString += fmt.Sprintf("%s: %v\n", key, value)
	}

	fmt.Println("Received configuration change request with parameters:")
	fmt.Println(dataToString)

	data := map[string]interface{}{
		"status":   "success",
		"received": params,
		"message":  fmt.Sprintf("Configuration updated with %s", dataToString),
	}
	c.JSON(200, data)
}

func main() {
	router := gin.Default()
	router.Use(CORSMiddleware())

	router.POST("/changeConfig", changeConfig)
	// router.Use(static.Serve("/", static.LocalFile("static", false)))
	// router.NoRoute(func(c *gin.Context) {
	// 	c.File("./static/index.html")
	// })

	fmt.Println("Starting server on localhost:8080")
	router.Run("localhost:8080")
}
