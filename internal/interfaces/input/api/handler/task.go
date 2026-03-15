package handler

import (
	"log"
	"net/http"
	"task-api/internal/core"
	"task-api/internal/dto"
	"task-api/pkg/errpkg"

	"github.com/gin-gonic/gin"
)

type TaskHandler struct {
	service core.TaskService
}

func NewTaskHandler(s core.TaskService) *TaskHandler {
	return &TaskHandler{service: s}
}

func (h *TaskHandler) CreateTask(c *gin.Context) {

	var req dto.CreateTaskReq

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("Error while unmarshal CreateTask: %v", err)
		h.handleUsecaseError(c, core.ErrInvalidrequest)
		return
	}

	task, err := h.service.CreateTask(c.Request.Context(), &core.Task{
		Title:  req.Title,
		Status: core.Status(req.Status),
	})
	if err != nil {
		log.Printf("Error while process CreateTask: %v", err)
		h.handleUsecaseError(c, err)
		return
	}

	c.JSON(http.StatusCreated, task)
}

func (h *TaskHandler) ListTasks(c *gin.Context) {
	tasks := h.service.ListTasks(c.Request.Context())
	c.JSON(http.StatusOK, tasks)
}

func (h *TaskHandler) handleUsecaseError(c *gin.Context, err error) {
	switch err {
	case core.ErrInvalidTitle:
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case core.ErrInvalidStatus:
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": errpkg.Wrap(err, "internal error").Error()})
	}
}
