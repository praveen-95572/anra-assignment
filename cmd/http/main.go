package main

import (
	"log"
	"task-api/internal/adapter/persistance/store"
	"task-api/internal/interfaces/input/api/handler"
	"task-api/internal/interfaces/input/api/routes"
	"task-api/internal/usecase"

	"github.com/gin-gonic/gin"
)

func main() {
	store := store.NewTaskSnapshot()
	service := usecase.NewTaskService(store)
	taskHandler := handler.NewTaskHandler(service)

	router := gin.Default()
	routes.RegisterTaskRoutes(router, taskHandler)

	log.Println("Server running on :8000")
	if err := router.Run(":8000"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
