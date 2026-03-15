package routes

import (
	"task-api/internal/interfaces/input/api/handler"

	"github.com/gin-gonic/gin"
)

func RegisterTaskRoutes(router *gin.Engine, taskHandler *handler.TaskHandler) {

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	tasks := router.Group("/tasks")

	tasks.POST("", taskHandler.CreateTask)
	tasks.GET("", taskHandler.ListTasks)

}
