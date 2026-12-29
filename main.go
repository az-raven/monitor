package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	router.LoadHTMLGlob("templates/*")

	title := GetEnvOrDefault("MONITOR_TITLE", "Service")
	useSound := GetEnvOrDefault("MONITOR_USE_SOUND", "0")
	browserRefreshInterval := GetEnvOrDefault("MONITOR_BROWSER_REFRESH_INTERVAL", "5")
	listenAddress := GetEnvOrDefault("MONITOR_LISTEN_ADDRESS", ":8080")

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
		})
	})

	go Monitor(&status, &message)

	router.Static("/static/", "static/")

	if err := router.Run(listenAddress); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
