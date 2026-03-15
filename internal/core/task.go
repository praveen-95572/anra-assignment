package core

import (
	"context"
)

type Status string

const (
	StatusTodo       Status = "todo"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

type Task struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status Status `json:"status"`
}

type TaskService interface {
	CreateTask(ctx context.Context, req *Task) (*Task, error)
	ListTasks(ctx context.Context) []Task
}
