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

func findTask(tasks []Task, id int) int {
	for index, task := range tasks {
		if task.ID == id {
			return index
		}
	}
	return -1
}

// CompleteTask marks a task as done and returns the updated slice and task.
func CompleteTask(tasks []Task, id int) ([]Task, Task, error) {
	if id <= 0 {
		return tasks, Task{}, fmt.Errorf("id must be a positive integer")
	}
	index := findTask(tasks, id)
	if index == -1 {
		return tasks, Task{}, fmt.Errorf("task #%d was not found", id)
	}
	if tasks[index].Done {
		return tasks, Task{}, fmt.Errorf("task #%d is already done", id)
	}
	tasks[index].Done = true
	return tasks, tasks[index], nil
}

// FilterTasks returns tasks matching "all", "pending" or "done".
func FilterTasks(tasks []Task, status string) ([]Task, error) {
	clean := strings.ToLower(strings.TrimSpace(status))
	if clean != "all" && clean != "pending" && clean != "done" {
		return nil, fmt.Errorf("status must be all, pending or done")
	}
	var filtered []Task
	for _, task := range tasks {
		switch clean {
		case "all":
			filtered = append(filtered, task)
		case "pending":
			if !task.Done {
				filtered = append(filtered, task)
			}
		case "done":
			if task.Done {
				filtered = append(filtered, task)
			}
		}
	}
	if filtered == nil {
		filtered = []Task{}
	}
	return filtered, nil
}

func validateTasks(tasks []Task) error {
	seen := map[int]bool{}
	for index, task := range tasks {
		if task.ID <= 0 {
			return fmt.Errorf("task at position %d has an invalid id", index+1)
		}
		if seen[task.ID] {
			return fmt.Errorf("duplicate task id %d", task.ID)
		}
		seen[task.ID] = true
		if strings.TrimSpace(task.Title) == "" {
			return fmt.Errorf("task #%d has an empty title", task.ID)
		}
	}
	return nil
}

