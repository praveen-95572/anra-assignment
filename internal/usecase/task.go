package usecase

import (
	"context"
	"task-api/internal/adapter/persistance/store"
	"task-api/internal/core"

	"github.com/google/uuid"
)

type TaskService struct {
	store store.TaskStore
}

func NewTaskService(s store.TaskStore) *TaskService {
	return &TaskService{store: s}
}

func (s *TaskService) CreateTask(ctx context.Context, req *core.Task) (*core.Task, error) {

	if req.Title == "" || len(req.Title) > 200 {
		return nil, core.ErrInvalidTitle
	}

	status := req.Status

	if status == "" {
		status = core.StatusTodo
	}

	if status != core.StatusTodo &&
		status != core.StatusInProgress &&
		status != core.StatusDone {
		return nil, core.ErrInvalidStatus
	}

	task := core.Task{
		ID:     uuid.New().String(),
		Title:  req.Title,
		Status: status,
	}

	createdTask := s.store.Create(task)

	return &createdTask, nil
}

func (s *TaskService) ListTasks(ctx context.Context) []core.Task {
	return s.store.List()
}
