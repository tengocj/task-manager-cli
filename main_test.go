package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runTask(args ...string) (string, error) {
	var out bytes.Buffer
	err := run(args, &out)
	return out.String(), err
}

func TestRunAddListDone(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")

	out, err := runTask("add", "--file", path, "List old", "sneakers")
	if err != nil {
		t.Fatalf("add error: %v", err)
	}
	if out != "Added #1: List old sneakers\n" {
		t.Fatalf("add output = %q", out)
	}
	if _, err := runTask("add", "--file", path, "Ship sold pair"); err != nil {
		t.Fatalf("second add error: %v", err)
	}

	out, err = runTask("list", "--file", path)
	if err != nil {
		t.Fatalf("list error: %v", err)
	}
	for _, part := range []string{"[ ] 1. List old sneakers", "[ ] 2. Ship sold pair", "0 of 2 tasks done."} {
		if !strings.Contains(out, part) {
			t.Fatalf("list output missing %q:\n%s", part, out)
		}
	}

	out, err = runTask("done", "--file", path, "1")
	if err != nil {
		t.Fatalf("done error: %v", err)
	}
	if out != "Completed #1: List old sneakers\n" {
		t.Fatalf("done output = %q", out)
	}

	out, err = runTask("list", "--file", path, "--status", "done")
	if err != nil {
		t.Fatalf("filtered list error: %v", err)
	}
	if !strings.Contains(out, "[x] 1. List old sneakers") || strings.Contains(out, "2. Ship sold pair") {
		t.Fatalf("unexpected filtered list output:\n%s", out)
	}
	if !strings.Contains(out, "1 of 2 tasks done.") {
		t.Fatalf("missing footer:\n%s", out)
	}
}

func TestRunEmptyListAndNoMatches(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	out, err := runTask("list", "--file", path)
	if err != nil || out != "No tasks found.\n" {
		t.Fatalf("empty list = %q, %v", out, err)
	}

	if _, err := runTask("add", "--file", path, "Only task"); err != nil {
		t.Fatal(err)
	}
	out, err = runTask("list", "--file", path, "--status", "done")
	if err != nil {
		t.Fatalf("no-match list error: %v", err)
	}
	if !strings.Contains(out, "No matching tasks.") || !strings.Contains(out, "0 of 1 tasks done.") {
		t.Fatalf("unexpected no-match output:\n%s", out)
	}
}

func TestRunListSearch(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	if _, err := runTask("add", "--file", path, "List old sneakers"); err != nil {
		t.Fatal(err)
	}
	if _, err := runTask("add", "--file", path, "Ship pair to buyer"); err != nil {
		t.Fatal(err)
	}
	if _, err := runTask("add", "--file", path, "Take photos of old Dunk"); err != nil {
		t.Fatal(err)
	}
	if _, err := runTask("done", "--file", path, "1"); err != nil {
		t.Fatal(err)
	}

	out, err := runTask("list", "--file", path, "--search", "old")
	if err != nil {
		t.Fatalf("list search error: %v", err)
	}
	if !strings.Contains(out, "[x] 1. List old sneakers") ||
		!strings.Contains(out, "[ ] 3. Take photos of old Dunk") ||
		strings.Contains(out, "Ship pair to buyer") {
		t.Fatalf("unexpected search output:\n%s", out)
	}
	if !strings.Contains(out, "1 of 3 tasks done.") {
		t.Fatalf("missing footer:\n%s", out)
	}

	out, err = runTask("list", "--file", path, "--status", "pending", "--search", "old")
	if err != nil {
		t.Fatalf("combined filter error: %v", err)
	}
	if strings.Contains(out, "List old sneakers") || !strings.Contains(out, "Take photos of old Dunk") {
		t.Fatalf("unexpected combined filter output:\n%s", out)
	}

	out, err = runTask("list", "--file", path, "--search", "zzz")
	if err != nil {
		t.Fatalf("empty search result error: %v", err)
	}
	if !strings.Contains(out, "No matching tasks.") {
		t.Fatalf("missing no-match message:\n%s", out)
	}

	_, err = runTask("list", "--file", path, "--search", "   ")
	if err == nil || !strings.Contains(err.Error(), "cannot be empty") {
		t.Fatalf("blank search error = %v", err)
	}
}

func TestRunRemoveTask(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	if _, err := runTask("add", "--file", path, "List old sneakers"); err != nil {
		t.Fatal(err)
	}
	if _, err := runTask("add", "--file", path, "Ship sold pair"); err != nil {
		t.Fatal(err)
	}

	out, err := runTask("remove", "--file", path, "1")
	if err != nil {
		t.Fatalf("remove error: %v", err)
	}
	if out != "Removed #1: List old sneakers\n" {
		t.Fatalf("remove output = %q", out)
	}
	tasks, err := LoadTasks(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 || tasks[0].ID != 2 {
		t.Fatalf("remaining tasks = %+v", tasks)
	}

	_, err = runTask("remove", "--file", path, "1")
	if err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("missing task error = %v", err)
	}
	_, err = runTask("remove", "--file", path, "one")
	if err == nil || !strings.Contains(err.Error(), "positive integer") {
		t.Fatalf("bad id error = %v", err)
	}
}

func TestRunReopenTask(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	if _, err := runTask("add", "--file", path, "List old sneakers"); err != nil {
		t.Fatal(err)
	}
	if _, err := runTask("done", "--file", path, "1"); err != nil {
		t.Fatal(err)
	}

	out, err := runTask("reopen", "--file", path, "1")
	if err != nil {
		t.Fatalf("reopen error: %v", err)
	}
	if out != "Reopened #1: List old sneakers\n" {
		t.Fatalf("reopen output = %q", out)
	}
	tasks, err := LoadTasks(path)
	if err != nil {
		t.Fatal(err)
	}
	if tasks[0].Done {
		t.Fatalf("task still done: %+v", tasks)
	}

	_, err = runTask("reopen", "--file", path, "1")
	if err == nil || !strings.Contains(err.Error(), "is not done") {
		t.Fatalf("second reopen error = %v", err)
	}
	_, err = runTask("reopen", "--file", path)
	if err == nil || !strings.Contains(err.Error(), "exactly one task id") {
		t.Fatalf("missing id error = %v", err)
	}
}

func TestRunEditTask(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	if _, err := runTask("add", "--file", path, "List old sneakers"); err != nil {
		t.Fatal(err)
	}
	if _, err := runTask("add", "--file", path, "Ship sold pair"); err != nil {
		t.Fatal(err)
	}

	out, err := runTask("edit", "--file", path, "1", "List", "old", "pairs")
	if err != nil {
		t.Fatalf("edit error: %v", err)
	}
	if out != "Updated #1: List old pairs\n" {
		t.Fatalf("edit output = %q", out)
	}
	tasks, err := LoadTasks(path)
	if err != nil {
		t.Fatal(err)
	}
	if tasks[0].Title != "List old pairs" || tasks[1].Title != "Ship sold pair" {
		t.Fatalf("saved tasks = %+v", tasks)
	}

	_, err = runTask("edit", "--file", path, "1")
	if err == nil || !strings.Contains(err.Error(), "id and title") {
		t.Fatalf("missing title error = %v", err)
	}
	_, err = runTask("edit", "--file", path, "abc", "New title")
	if err == nil || !strings.Contains(err.Error(), "positive integer") {
		t.Fatalf("bad id error = %v", err)
	}
}

func TestRunClearDoneTasks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	for _, title := range []string{"First", "Second", "Third"} {
		if _, err := runTask("add", "--file", path, title); err != nil {
			t.Fatalf("add %q error: %v", title, err)
		}
	}
	if _, err := runTask("done", "--file", path, "1"); err != nil {
		t.Fatalf("done 1 error: %v", err)
	}
	if _, err := runTask("done", "--file", path, "3"); err != nil {
		t.Fatalf("done 3 error: %v", err)
	}
	out, err := runTask("clear", "--file", path)
	if err != nil {
		t.Fatalf("clear error: %v", err)
	}
	if out != "Cleared 2 completed tasks.\n" {
		t.Fatalf("clear output = %q", out)
	}
	tasks, err := LoadTasks(path)
	if err != nil {
		t.Fatalf("LoadTasks error: %v", err)
	}
	if len(tasks) != 1 || tasks[0].ID != 2 || tasks[0].Title != "Second" || tasks[0].Done {
		t.Fatalf("tasks after clear = %+v", tasks)
	}
	out, err = runTask("clear", "--file", path)
	if err != nil || out != "No completed tasks to clear.\n" {
		t.Fatalf("second clear = %q, %v", out, err)
	}

	single := filepath.Join(t.TempDir(), "single.json")
	if _, err := runTask("add", "--file", single, "Only"); err != nil {
		t.Fatal(err)
	}
	if _, err := runTask("done", "--file", single, "1"); err != nil {
		t.Fatal(err)
	}
	out, err = runTask("clear", "--file", single)
	if err != nil || out != "Cleared 1 completed task.\n" {
		t.Fatalf("single clear = %q, %v", out, err)
	}
	if _, err := runTask("clear", "--file", path, "extra"); err == nil ||
		!strings.Contains(err.Error(), "unexpected argument") {
		t.Fatalf("extra arg error = %v", err)
	}
}

func TestRunListSorting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	for _, title := range []string{"Zebra", "apple", "Mango"} {
		if _, err := runTask("add", "--file", path, title); err != nil {
			t.Fatalf("add %q error: %v", title, err)
		}
	}
	if _, err := runTask("done", "--file", path, "1"); err != nil {
		t.Fatal(err)
	}
	out, err := runTask("list", "--file", path, "--sort", "title")
	if err != nil {
		t.Fatalf("sorted list error: %v", err)
	}
	if !(strings.Index(out, "apple") < strings.Index(out, "Mango") &&
		strings.Index(out, "Mango") < strings.Index(out, "Zebra")) {
		t.Fatalf("title sort order wrong:\n%s", out)
	}
	out, err = runTask("list", "--file", path, "--sort", "status", "--reverse")
	if err != nil {
		t.Fatalf("status reverse error: %v", err)
	}
	if !(strings.Index(out, "[x] 1. Zebra") < strings.Index(out, "[ ] 2. apple")) {
		t.Fatalf("status reverse order wrong:\n%s", out)
	}
	if _, err := runTask("list", "--file", path, "--reverse"); err == nil ||
		!strings.Contains(err.Error(), "--reverse requires --sort") {
		t.Fatalf("reverse without sort error = %v", err)
	}
	if _, err := runTask("list", "--file", path, "--sort", "priority"); err == nil ||
		!strings.Contains(err.Error(), "sort must be") {
		t.Fatalf("bad sort error = %v", err)
	}
}

func TestRunValidationErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")

	tests := []struct {
		args []string
		want string
	}{
		{[]string{"add", "--file", path}, "title is required"},
		{[]string{"done", "--file", path}, "exactly one task id"},
		{[]string{"done", "--file", path, "abc"}, "positive integer"},
		{[]string{"done", "--file", path, "5"}, "not found"},
		{[]string{"list", "--file", path, "--status", "later"}, "status must be"},
		{[]string{"nope", "--file", path}, "unknown command"},
	}
	for _, tt := range tests {
		if _, err := runTask(tt.args...); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Fatalf("runTask(%v) error = %v, want it to contain %q", tt.args, err, tt.want)
		}
	}
	if _, statErr := os.Stat(path); !os.IsNotExist(statErr) {
		t.Fatalf("invalid commands should not create the task file")
	}
}

func TestRunMalformedFileIsNotOverwritten(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	original := `{"tasks": [broken`
	if err := os.WriteFile(path, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := runTask("add", "--file", path, "New task"); err == nil || !strings.Contains(err.Error(), "could not read task file") {
		t.Fatalf("error = %v, want malformed file error", err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != original {
		t.Fatalf("file was overwritten: %q, %v", string(data), err)
	}
}
