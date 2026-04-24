package main

import (
	"time"
)

const (
	StatusTodo       = "todo"
	StatusInProgress = "in-progress"
	StatusDone       = "done"

	HighPriority   = "high"
	MediumPriority = "medium"
	LowPriority    = "low"
)

// const filePath = "tasks.json"

// Task represents a single task in the system.
// json tags control how fields appear when saved to / loaded from JSON.

type Task struct {
	ID          int    `json:"id"`
	Description string `json:"description"`
	Status      string `json:"status"`
	Priority    string `json:"priority"`
	DueDate     string `json:"dueDate"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

// newTask is a constructor — always creates a task with correct defaults.
func newTask(id int, description string, priority string, dueDate string) Task {
	now := time.Now().Format(time.RFC3339) // "2024-01-15T10:30:00+05:30" format

	if priority == "" {
		priority = MediumPriority
	}

	return Task{
		ID:          id,
		Description: description,
		Status:      StatusTodo,
		Priority:    priority,
		DueDate:     dueDate,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

// JSON helpers

// nextID returns max existing ID + 1.
// Safe even on an empty list (returns 1)
func nextID(tasks []Task) int {
	max := 0
	for _, task := range tasks {
		if task.ID > max {
			max = task.ID
		}
	}
	return max + 1
}
