package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	router.LoadHTMLGlob("templates/*")

	title := GetEnvOrDefault("MONITOR_TITLE", "Service")
	useSound := GetEnvOrDefault("MONITOR_USE_SOUND", "0")
	browserRefreshInterval := GetEnvOrDefault("MONITOR_BROWSER_REFRESH_INTERVAL", "5")
	listenAddress := GetEnvOrDefault("MONITOR_LISTEN_ADDRESS", ":8080")

	hostname, err := os.Hostname()
	if err != nil {
		_ = fmt.Errorf("Failed to get hostname, using `unknown`. Error: %s", err.Error())
		hostname = "unknown"
	}

	status := true
	message := ""

	router.GET("/", func(c *gin.Context) {
		statusClass := "UP"
		if !status {
			statusClass = "DOWN"
		}

		c.Header("Refresh", browserRefreshInterval)
		c.HTML(http.StatusOK, "index.tmpl", gin.H{
			"status":      statusClass,
			"title":       title,
			"soundActive": useSound == "1" && !status,
			"message":     message,
			"hostname":    hostname,
		})
	})

	started := time.Now()

	router.GET("/healthz", func(c *gin.Context) {
		duration := time.Since(started)
		if duration.Seconds() > 10 {
			c.JSON(http.StatusInternalServerError, gin.H{
				"Success": false,
				"Error": gin.H{
					"Code":    "internal_server_error",
					"Message": "haha jonathan i am failing a health check",
				},
			})
		} else {
			c.JSON(http.StatusOK, gin.H{
				"Success": true,
				"Data": gin.H{
					"Uptime": duration.Seconds(),
				},
			})
		}
	})

	go Monitor(&status, &message)

	router.Static("/static/", "static/")

	if err := router.Run(listenAddress); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
