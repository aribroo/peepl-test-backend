package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/aribroo/test-backend/database"
	"github.com/aribroo/test-backend/models"
	"github.com/aribroo/test-backend/redis"
	"github.com/aribroo/test-backend/repository"
	"github.com/gin-gonic/gin"
)

func CreateClient(c *gin.Context) {
	var req models.ClientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	id, err := repository.CreateClient(database.DB, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create client"})
		return
	}

	client, _ := repository.GetClientByID(database.DB, id)
	saveClientToCache(client)

	c.JSON(http.StatusCreated, gin.H{"message": "Client created", "data": client})
}

func GetAllClients(c *gin.Context) {
	cacheKey := "clients:all"

	if val, err := redis.Get(cacheKey); err == nil {
		var clients []models.Client
		if json.Unmarshal([]byte(val), &clients) == nil {
			c.JSON(http.StatusOK, gin.H{
				"message": "Clients retrieved from cache",
				"data":    clients,
			})
			return
		}
	}

	clients, err := repository.GetAllClients(database.DB)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch clients",
		})
		return
	}

	data, _ := json.Marshal(clients)
	redis.Set(cacheKey, data, 24*time.Hour)

	c.JSON(http.StatusOK, gin.H{
		"message": "Clients retrieved successfully",
		"data":    clients,
	})
}

func GetClientByID(c *gin.Context) {
	id := c.Param("id")
	cacheKey := fmt.Sprintf("client:%s", id)
	if val, err := redis.Get(cacheKey); err == nil {
		var client models.Client
		if json.Unmarshal([]byte(val), &client) == nil {
			c.JSON(http.StatusOK, gin.H{"message": "Client from cache", "data": client})
			return
		}
	}

	client, err := repository.GetClientByID(database.DB, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Client not found"})
		return
	}
	saveClientToCache(client)
	c.JSON(http.StatusOK, gin.H{"message": "Client retrieved", "data": client})
}

func UpdateClient(c *gin.Context) {
	id := c.Param("id")
	var req models.ClientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := repository.UpdateClient(database.DB, id, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update client"})
		return
	}

	client, err := repository.GetClientByID(database.DB, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve updated client"})
		return
	}

	redis.Delete(fmt.Sprintf("client:%s", id))
	redis.Delete("clients:all")

	saveClientToCache(client)
	saveAllClientsToCache()

	c.JSON(http.StatusOK, gin.H{
		"message": "Client updated successfully",
		"data":    client,
	})
}

func DeleteClient(c *gin.Context) {
	id := c.Param("id")

	err := repository.DeleteClient(database.DB, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete client"})
		return
	}

	redis.Delete(fmt.Sprintf("client:%s", id))
	redis.Delete("clients:all")

	c.JSON(http.StatusOK, gin.H{
		"message": "Client deleted successfully",
	})
}

func saveClientToCache(client *models.Client) {
	cacheKey := fmt.Sprintf("client:%d", client.ID)
	data, _ := json.Marshal(client)
	redis.Set(cacheKey, data, 24*time.Hour)
}

func saveAllClientsToCache() {
	clients, err := repository.GetAllClients(database.DB)
	if err != nil {
		return
	}
	data, _ := json.Marshal(clients)
	redis.Set("clients:all", data, 24*time.Hour)
}
