package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const defaultTasksFile = "tasks.json"

// Task is one item on the to-do list.
type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

// TaskFile is the JSON storage layout.
type TaskFile struct {
	Tasks []Task `json:"tasks"`
}

func nextTaskID(tasks []Task) int {
	nextID := 1
	for _, task := range tasks {
		if task.ID >= nextID {
			nextID = task.ID + 1
		}
	}
	return nextID
}

// AddTask validates a title, appends a new task and returns the updated slice.
func AddTask(tasks []Task, title string) ([]Task, Task, error) {
	cleanTitle := strings.Join(strings.Fields(title), " ")
	if cleanTitle == "" {
		return tasks, Task{}, fmt.Errorf("title cannot be empty")
	}
	task := Task{ID: nextTaskID(tasks), Title: cleanTitle, Done: false}
	return append(tasks, task), task, nil
}

