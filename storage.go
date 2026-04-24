package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const filePath = "tasks.json"

// loadTasks reads tasks.json and returns all tasks.
// If the file doesn't exist yet, it returns an empty slice (not an error).
func loadTasks() ([]Task, error) {
	// File doesn't exist yet → first run, return empty list
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return []Task{}, nil
	}

	// file exists, read it
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("could not read %s: %w", filePath, err)
	}

	// If the file is empty, return an empty slice
	if len(data) == 0 {
		return []Task{}, nil
	}

	var tasks []Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, fmt.Errorf("could not parse %s: %w", filePath, err)
	}

	return tasks, nil
}

// saveTasks writes all tasks back to tasks.json (pretty-printed)
func saveTasks(tasks []Task) error {
	// MarshalIndent = human-readable JSON with 2-space indentation
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return fmt.Errorf("could not encode tasks: %w", err)
	}

	// 0644 → owner can read/write, others can only read
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("could not write %s: %w", filePath, err)
	}

	return nil
}
