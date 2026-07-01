package main

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"eventlog/internal/model"
	"eventlog/internal/store"
)

func main() {
	memStore := store.NewMemoryStore()

	r := gin.Default()

	r.POST("/events", func(c *gin.Context) {
		var req model.CreateEventRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
			return
		}

		req.Type = strings.TrimSpace(req.Type)
		req.Source = strings.TrimSpace(req.Source)
		req.Message = strings.TrimSpace(req.Message)

		if req.Type == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "type is required"})
			return
		}
		if !model.ValidTypes[req.Type] {
			c.JSON(http.StatusBadRequest, gin.H{"error": "type must be one of: user_action, system, error, info"})
			return
		}
		if req.Message == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "message is required"})
			return
		}
		if req.Source == "" {
			req.Source = "web_client"
		}

		event := memStore.Create(req.Type, req.Source, req.Message)
		c.JSON(http.StatusCreated, event)
	})

	r.GET("/events", func(c *gin.Context) {
		typeFilter := strings.TrimSpace(c.Query("type"))
		if typeFilter != "" && !model.ValidTypes[typeFilter] {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid type filter"})
			return
		}

		events := memStore.List(typeFilter)
		if events == nil {
			events = []model.Event{}
		}
		c.JSON(http.StatusOK, events)
	})

	r.StaticFile("/", "./static/index.html")
	r.Static("/static", "./static")

	r.Run(":8080")
}
