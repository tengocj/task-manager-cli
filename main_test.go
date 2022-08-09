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

