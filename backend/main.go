package main

import (
	"fmt"
	"os/exec"

	"github.com/gin-contrib/static"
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

	if id, ok := params["id"].(string); ok {
		extraVars := ""
		for key, value := range params {
			if key == "id" {
				continue
			}
			extraVars += fmt.Sprintf("%s=%v ", key, value)
		}
		cmd := exec.Command("ansible-playbook", "./playbooks/update"+id+".yaml", "-i", "./inventory/hosts.yaml", "--extra-vars", extraVars)
		output, err := cmd.CombinedOutput()
		if err != nil {
			c.JSON(500, gin.H{
				"status":  "error",
				"message": fmt.Sprintf("Failed to run %s playbook: %v", id, err),
				"output":  string(output),
			})
			return
		}
		c.JSON(200, gin.H{
			"status":   "success",
			"message":  id + " playbook executed",
			"output":   string(output),
			"received": params,
		})
		return
	}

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
	router.GET("/online", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "online",
			"message": "API is reachable",
		})
	})
	router.Use(static.Serve("/", static.LocalFile("./static", false)))
	router.NoRoute(func(c *gin.Context) {
		c.File("./static/index.html")
	})

	fmt.Println("Starting server on 0.0.0.0:8080 (reachable from LAN), frontend served from ./static")
	router.Run("0.0.0.0:8080")

	// // Local development
	// fmt.Println("Starting server on localhost:8080")
	// router.Run("localhost:8080")

}
