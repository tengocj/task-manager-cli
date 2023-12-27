package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestAddTaskAndNextID(t *testing.T) {
	tasks, first, err := AddTask(nil, "  Buy   sneaker cleaner  ")
	if err != nil {
		t.Fatalf("AddTask error: %v", err)
	}
	if first.ID != 1 || first.Title != "Buy sneaker cleaner" || first.Done {
		t.Fatalf("unexpected first task: %+v", first)
	}
	tasks, second, err := AddTask(tasks, "Buy sneaker cleaner")
	if err != nil {
		t.Fatalf("second AddTask error: %v", err)
	}
	if second.ID != 2 || len(tasks) != 2 {
		t.Fatalf("duplicate titles should get new ids: %+v", tasks)
	}
}

func TestAddTaskRejectsEmptyTitle(t *testing.T) {
	for _, title := range []string{"", "   ", "\t\n"} {
		if _, _, err := AddTask(nil, title); err == nil {
			t.Fatalf("AddTask(%q) succeeded, want error", title)
		}
	}
}

func TestCompleteTask(t *testing.T) {
	tasks, _, _ := AddTask(nil, "List old sneakers")
	tasks, _, _ = AddTask(tasks, "Ship sold pair")

	updated, task, err := CompleteTask(tasks, 2)
	if err != nil {
		t.Fatalf("CompleteTask error: %v", err)
	}
	if !task.Done || !updated[1].Done || updated[0].Done {
		t.Fatalf("unexpected done flags: %+v", updated)
	}

	if _, _, err := CompleteTask(updated, 2); err == nil || !strings.Contains(err.Error(), "already done") {
		t.Fatalf("second CompleteTask error = %v, want already done", err)
	}
	if _, _, err := CompleteTask(updated, 99); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("missing CompleteTask error = %v, want not found", err)
	}
	if _, _, err := CompleteTask(updated, 0); err == nil || !strings.Contains(err.Error(), "positive") {
		t.Fatalf("invalid id CompleteTask error = %v, want positive id error", err)
	}
}

func TestRemoveTask(t *testing.T) {
	tasks, _, _ := AddTask(nil, "List old sneakers")
	tasks, _, _ = AddTask(tasks, "Ship sold pair")
	tasks, _, _ = AddTask(tasks, "Take photos")

	updated, removed, err := RemoveTask(tasks, 2)
	if err != nil {
		t.Fatalf("RemoveTask error: %v", err)
	}
	if removed.ID != 2 || removed.Title != "Ship sold pair" {
		t.Fatalf("removed = %+v", removed)
	}
	if len(updated) != 2 || updated[0].ID != 1 || updated[1].ID != 3 {
		t.Fatalf("updated = %+v", updated)
	}
	if _, _, err := RemoveTask(updated, 2); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("missing remove error = %v", err)
	}
	if _, _, err := RemoveTask(updated, -1); err == nil || !strings.Contains(err.Error(), "positive") {
		t.Fatalf("bad id remove error = %v", err)
	}
}

func TestClearDone(t *testing.T) {
	tasks := []Task{
		{ID: 1, Title: "First", Done: true},
		{ID: 2, Title: "Second", Done: false},
		{ID: 3, Title: "Third", Done: true},
	}
	updated, cleared := ClearDone(tasks)
	if cleared != 2 || len(updated) != 1 || updated[0].ID != 2 {
		t.Fatalf("ClearDone = %+v, %d", updated, cleared)
	}
	unchanged, cleared := ClearDone(updated)
	if cleared != 0 || len(unchanged) != 1 || unchanged[0].ID != 2 {
		t.Fatalf("ClearDone on pending tasks = %+v, %d", unchanged, cleared)
	}
	empty, cleared := ClearDone(nil)
	if cleared != 0 || empty == nil || len(empty) != 0 {
		t.Fatalf("ClearDone(nil) = %#v, %d", empty, cleared)
	}
}

func TestReopenTask(t *testing.T) {
	tasks, _, _ := AddTask(nil, "List old sneakers")
	tasks, _, _ = AddTask(tasks, "Ship sold pair")
	tasks, _, _ = CompleteTask(tasks, 1)

	updated, task, err := ReopenTask(tasks, 1)
	if err != nil {
		t.Fatalf("ReopenTask error: %v", err)
	}
	if task.Done || updated[0].Done {
		t.Fatalf("task should be pending after reopen: %+v", updated)
	}
	if _, _, err := ReopenTask(updated, 1); err == nil || !strings.Contains(err.Error(), "is not done") {
		t.Fatalf("pending reopen error = %v", err)
	}
	if _, _, err := ReopenTask(updated, 9); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("missing reopen error = %v", err)
	}
	if _, _, err := ReopenTask(updated, 0); err == nil || !strings.Contains(err.Error(), "positive") {
		t.Fatalf("bad id reopen error = %v", err)
	}
}

func TestSortTasks(t *testing.T) {
	tasks := []Task{
		{ID: 1, Title: "Zebra", Done: true},
		{ID: 2, Title: "apple", Done: false},
		{ID: 3, Title: "Mango", Done: false},
		{ID: 4, Title: "Berry", Done: true},
	}
	byTitle, err := SortTasks(tasks, "title", false)
	if err != nil {
		t.Fatalf("SortTasks title error: %v", err)
	}
	wantTitle := []int{2, 4, 3, 1}
	for i, id := range wantTitle {
		if byTitle[i].ID != id {
			t.Fatalf("title order = %+v, want ids %v", byTitle, wantTitle)
		}
	}
	reversed, err := SortTasks(tasks, "title", true)
	if err != nil {
		t.Fatalf("SortTasks reverse error: %v", err)
	}
	if reversed[0].ID != 1 || reversed[3].ID != 2 {
		t.Fatalf("reverse title order = %+v", reversed)
	}
	byStatus, err := SortTasks(tasks, "status", false)
	if err != nil {
		t.Fatalf("SortTasks status error: %v", err)
	}
	wantStatus := []int{2, 3, 1, 4}
	for i, id := range wantStatus {
		if byStatus[i].ID != id {
			t.Fatalf("status order = %+v, want ids %v", byStatus, wantStatus)
		}
	}
	byID, err := SortTasks(tasks, " ID ", true)
	if err != nil || byID[0].ID != 4 || byID[3].ID != 1 {
		t.Fatalf("reverse id order = %+v, %v", byID, err)
	}
	if tasks[0].ID != 1 || tasks[1].ID != 2 {
		t.Fatalf("SortTasks changed original order: %+v", tasks)
	}
	if _, err := SortTasks(tasks, "priority", false); err == nil ||
		!strings.Contains(err.Error(), "sort must be") {
		t.Fatalf("bad sort error = %v", err)
	}
}

func TestEditTask(t *testing.T) {
	tasks, _, _ := AddTask(nil, "List old sneakers")
	tasks, _, _ = AddTask(tasks, "Ship sold pair")
	tasks, _, _ = CompleteTask(tasks, 2)

	updated, task, err := EditTask(tasks, 1, "  List   old sneakers  ")
	if err != nil {
		t.Fatalf("EditTask error: %v", err)
	}
	if task.ID != 1 || task.Title != "List old sneakers" || task.Done {
		t.Fatalf("updated task = %+v", task)
	}
	if updated[1].Done != true || updated[1].Title != "Ship sold pair" {
		t.Fatalf("other tasks changed: %+v", updated)
	}

	if _, _, err := EditTask(updated, 2, "Ship pair today"); err != nil {
		t.Fatalf("edit done task error: %v", err)
	}
	if _, _, err := EditTask(updated, 1, "   "); err == nil || !strings.Contains(err.Error(), "title cannot be empty") {
		t.Fatalf("empty title error = %v", err)
	}
	if _, _, err := EditTask(updated, 9, "Missing"); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("missing task error = %v", err)
	}
	if _, _, err := EditTask(updated, 0, "Bad id"); err == nil || !strings.Contains(err.Error(), "positive") {
		t.Fatalf("bad id error = %v", err)
	}
}

func TestFilterTasks(t *testing.T) {
	tasks, _, _ := AddTask(nil, "One")
	tasks, _, _ = AddTask(tasks, "Two")
	tasks, _, _ = AddTask(tasks, "Three")
	tasks, _, _ = CompleteTask(tasks, 2)

	all, err := FilterTasks(tasks, "all")
	if err != nil || len(all) != 3 {
		t.Fatalf("all filter = %+v, %v", all, err)
	}
	pending, err := FilterTasks(tasks, " PENDING ")
	if err != nil || len(pending) != 2 || pending[0].ID != 1 || pending[1].ID != 3 {
		t.Fatalf("pending filter = %+v, %v", pending, err)
	}
	done, err := FilterTasks(tasks, "done")
	if err != nil || len(done) != 1 || done[0].ID != 2 {
		t.Fatalf("done filter = %+v, %v", done, err)
	}
	if _, err := FilterTasks(tasks, "later"); err == nil {
		t.Fatal("invalid status filter succeeded, want error")
	}
}

func TestSearchTasks(t *testing.T) {
	tasks, _, _ := AddTask(nil, "List old sneakers")
	tasks, _, _ = AddTask(tasks, "Ship pair to buyer")
	tasks, _, _ = AddTask(tasks, "Take photos of old Dunk")
	tasks, _, _ = CompleteTask(tasks, 1)

	matches, err := SearchTasks(tasks, "  OLD ")
	if err != nil {
		t.Fatalf("SearchTasks error: %v", err)
	}
	if len(matches) != 2 || matches[0].ID != 1 || matches[1].ID != 3 {
		t.Fatalf("search matches = %+v", matches)
	}
	matches, err = SearchTasks(tasks, "ship")
	if err != nil || len(matches) != 1 || matches[0].ID != 2 {
		t.Fatalf("ship search = %+v, %v", matches, err)
	}
	if _, err := SearchTasks(tasks, "   "); err == nil || !strings.Contains(err.Error(), "cannot be empty") {
		t.Fatalf("empty search error = %v", err)
	}
}

func TestSaveLoadPersistenceAndMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "tasks.json")
	missing, err := LoadTasks(path)
	if err != nil || len(missing) != 0 {
		t.Fatalf("LoadTasks missing = %+v, %v", missing, err)
	}

	tasks, _, _ := AddTask(nil, "List old sneakers")
	tasks, _, _ = AddTask(tasks, "Ship sold pair")
	tasks, _, _ = CompleteTask(tasks, 1)
	if err := SaveTasks(path, tasks); err != nil {
		t.Fatalf("SaveTasks error: %v", err)
	}
	loaded, err := LoadTasks(path)
	if err != nil {
		t.Fatalf("LoadTasks error: %v", err)
	}
	if !reflect.DeepEqual(loaded, tasks) {
		t.Fatalf("loaded = %+v, want %+v", loaded, tasks)
	}
}

func TestLoadTasksMalformedJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	if err := os.WriteFile(path, []byte("[not an object"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadTasks(path); err == nil || !strings.Contains(err.Error(), "could not read task file") {
		t.Fatalf("error = %v, want malformed file error", err)
	}
}

func TestLoadTasksRejectsInvalidData(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{"empty title", `{"tasks":[{"id":1,"title":"  ","done":false}]}`, "empty title"},
		{"bad id", `{"tasks":[{"id":0,"title":"Task","done":false}]}`, "invalid id"},
		{"duplicate id", `{"tasks":[{"id":1,"title":"A","done":false},{"id":1,"title":"B","done":false}]}`, "duplicate task id 1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "tasks.json")
			if err := os.WriteFile(path, []byte(tt.content), 0o644); err != nil {
				t.Fatal(err)
			}
			if _, err := LoadTasks(path); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}
