package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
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

// RemoveTask deletes a task and returns the updated slice and removed task.
func RemoveTask(tasks []Task, id int) ([]Task, Task, error) {
	if id <= 0 {
		return tasks, Task{}, fmt.Errorf("id must be a positive integer")
	}
	index := findTask(tasks, id)
	if index == -1 {
		return tasks, Task{}, fmt.Errorf("task #%d was not found", id)
	}
	removed := tasks[index]
	updated := append(tasks[:index], tasks[index+1:]...)
	return updated, removed, nil
}

// ClearDone removes every completed task and returns the remaining tasks and
// how many were removed.
func ClearDone(tasks []Task) ([]Task, int) {
	remaining := make([]Task, 0, len(tasks))
	removed := 0
	for _, task := range tasks {
		if task.Done {
			removed++
			continue
		}
		remaining = append(remaining, task)
	}
	return remaining, removed
}

// ReopenTask marks a completed task as pending again.
func ReopenTask(tasks []Task, id int) ([]Task, Task, error) {
	if id <= 0 {
		return tasks, Task{}, fmt.Errorf("id must be a positive integer")
	}
	index := findTask(tasks, id)
	if index == -1 {
		return tasks, Task{}, fmt.Errorf("task #%d was not found", id)
	}
	if !tasks[index].Done {
		return tasks, Task{}, fmt.Errorf("task #%d is not done", id)
	}
	tasks[index].Done = false
	return tasks, tasks[index], nil
}

// SearchTasks returns tasks whose title contains the search text, ignoring
// letter case.
func SearchTasks(tasks []Task, search string) ([]Task, error) {
	needle := strings.ToLower(strings.TrimSpace(search))
	if needle == "" {
		return nil, fmt.Errorf("search text cannot be empty")
	}
	matches := []Task{}
	for _, task := range tasks {
		if strings.Contains(strings.ToLower(task.Title), needle) {
			matches = append(matches, task)
		}
	}
	return matches, nil
}

// SortTasks returns a sorted copy of the task list. Title order ignores letter
// case, and status order puts pending tasks before completed ones.
func SortTasks(tasks []Task, field string, reverse bool) ([]Task, error) {
	clean := strings.ToLower(strings.TrimSpace(field))
	var less func(a, b Task) bool
	switch clean {
	case "id":
		less = func(a, b Task) bool { return a.ID < b.ID }
	case "title":
		less = func(a, b Task) bool {
			return strings.ToLower(a.Title) < strings.ToLower(b.Title)
		}
	case "status":
		less = func(a, b Task) bool {
			if a.Done != b.Done {
				return !a.Done
			}
			return a.ID < b.ID
		}
	default:
		return nil, fmt.Errorf("sort must be id, title or status")
	}
	sorted := append([]Task(nil), tasks...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if reverse {
			return less(sorted[j], sorted[i])
		}
		return less(sorted[i], sorted[j])
	})
	return sorted, nil
}

// EditTask changes the title of an existing task.
func EditTask(tasks []Task, id int, title string) ([]Task, Task, error) {
	if id <= 0 {
		return tasks, Task{}, fmt.Errorf("id must be a positive integer")
	}
	cleanTitle := strings.Join(strings.Fields(title), " ")
	if cleanTitle == "" {
		return tasks, Task{}, fmt.Errorf("title cannot be empty")
	}
	index := findTask(tasks, id)
	if index == -1 {
		return tasks, Task{}, fmt.Errorf("task #%d was not found", id)
	}
	tasks[index].Title = cleanTitle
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

// LoadTasks reads the task file. A missing file is treated as an empty list.
func LoadTasks(path string) ([]Task, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []Task{}, nil
		}
		return nil, err
	}
	var file TaskFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("could not read task file %s: %w", path, err)
	}
	if file.Tasks == nil {
		file.Tasks = []Task{}
	}
	if err := validateTasks(file.Tasks); err != nil {
		return nil, fmt.Errorf("invalid task file %s: %w", path, err)
	}
	return file.Tasks, nil
}

// SaveTasks writes the task list atomically as indented JSON.
func SaveTasks(path string, tasks []Task) error {
	if tasks == nil {
		tasks = []Task{}
	}
	data, err := json.MarshalIndent(TaskFile{Tasks: tasks}, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	temp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	tempName := temp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			os.Remove(tempName)
		}
	}()
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tempName, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}
