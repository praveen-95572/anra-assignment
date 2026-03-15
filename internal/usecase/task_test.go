package usecase

import (
	"context"
	"task-api/internal/adapter/persistance/store"
	"task-api/internal/core"
	"testing"
)

func TestCreateTask(t *testing.T) {
	store := store.NewTaskSnapshot()
	service := NewTaskService(store)

	tests := []struct {
		name          string
		task          *core.Task
		expectedError error
	}{
		{
			name: "valid task",
			task: &core.Task{
				Title:  "Test Task",
				Status: core.StatusTodo,
			},
			expectedError: nil,
		},
		{
			name: "empty title",
			task: &core.Task{
				Title:  "",
				Status: core.StatusTodo,
			},
			expectedError: core.ErrInvalidTitle,
		},
		{
			name: "long title",
			task: &core.Task{
				Title:  string(make([]byte, 201)),
				Status: core.StatusTodo,
			},
			expectedError: core.ErrInvalidTitle,
		},
		{
			name: "invalid status",
			task: &core.Task{
				Title:  "Task",
				Status: "invalid_status",
			},
			expectedError: core.ErrInvalidStatus,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result, err := service.CreateTask(context.Background(), tc.task)

			if tc.expectedError != nil {
				if err != tc.expectedError {
					t.Errorf("expected error %v, got %v", tc.expectedError, err)
				}
				return
			}

			if err != nil {
				t.Errorf("expected no error, got %v", err)
				return
			}

			if result.Title != tc.task.Title {
				t.Errorf("expected title %s, got %s", tc.task.Title, result.Title)
			}
		})
	}
}
