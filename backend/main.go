package main

import (
	"log"

	"github.com/braiaan/dev-launch/core"
	"github.com/braiaan/dev-launch/handlers"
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

	ph := handlers.NewProjectHandler(store)

	api := r.Group("/api")
	{
		api.GET("/projects", ph.GetAll)
		api.GET("/projects/:name", ph.GetOne)
		api.POST("/projects", ph.Create)
		api.PUT("/projects/:name", ph.Update)
		api.DELETE("/projects/:name", ph.Delete)
	}

	log.Println("dev-launch backend running on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
