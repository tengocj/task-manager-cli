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

