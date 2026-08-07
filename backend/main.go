package main

import (
	"log"

	"dev-launch/core"
	"dev-launch/handlers"
	"github.com/gin-gonic/gin"
)

func main() {
	store, err := core.NewStore("config.json")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	r := gin.Default()

	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "http://localhost:4200")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	runner := core.NewRunner()
	ph := handlers.NewProjectHandler(store)
	rh := handlers.NewRunnerHandler(store, runner)

	api := r.Group("/api")
	{
		api.GET("/projects", ph.GetAll)
		api.GET("/projects/:name", ph.GetOne)
		api.POST("/projects", ph.Create)
		api.PUT("/projects/:name", ph.Update)
		api.DELETE("/projects/:name", ph.Delete)

		api.POST("/projects/:name/services/:service/start", rh.Start)
		api.POST("/projects/:name/services/:service/stop", rh.Stop)
		api.GET("/projects/:name/services/:service/status", rh.Status)
		api.GET("/projects/:name/services/:service/logs", rh.Logs)
	}

	log.Println("dev-launch backend running on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
