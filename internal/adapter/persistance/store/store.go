package store

import (
	"sync"
	"task-api/internal/core"
)

type TaskStore interface {
	Create(task core.Task) core.Task
	List() []core.Task
}

type TaskSnapshot struct {
	mu    sync.Mutex
	tasks []core.Task
}

func NewTaskSnapshot() *TaskSnapshot {
	return &TaskSnapshot{
		tasks: []core.Task{},
	}
}

func (m *TaskSnapshot) Create(task core.Task) core.Task {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.tasks = append(m.tasks, task)
	return task
}

func (m *TaskSnapshot) List() []core.Task {
	m.mu.Lock()
	defer m.mu.Unlock()

	return m.tasks
}
