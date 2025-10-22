package main

import (
	"log"
	"os"

	"github.com/aribroo/test-backend/database"
	"github.com/aribroo/test-backend/handler"
	"github.com/aribroo/test-backend/redis"
	"github.com/gin-gonic/gin"
)

func main() {
	database.InitDB()
	defer database.DB.Close()

	redis.InitRedis()
	defer redis.RDB.Close()

	r := gin.Default()
	api := r.Group("/api/v1")
	{
		api.POST("/clients", handler.CreateClient)
		api.GET("/clients", handler.GetAllClients)
		api.GET("/clients/:id", handler.GetClientByID)
		api.PATCH("/clients/:id", handler.UpdateClient)
		api.DELETE("/clients/:id", handler.DeleteClient)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Server running on port %s", port)
	r.Run(":" + port)
}
