package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func run(args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: task-manager <add|list|done|edit|reopen|remove|clear> [flags]")
	}

	switch args[0] {
	case "add":
		flags := flag.NewFlagSet("task-manager add", flag.ContinueOnError)
		flags.SetOutput(io.Discard)
		file := flags.String("file", defaultTasksFile, "JSON task file")
		if err := flags.Parse(args[1:]); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				fmt.Fprintln(stdout, "Usage: task-manager add [--file tasks.json] TITLE")
				return nil
			}
			return err
		}
		title := strings.Join(flags.Args(), " ")
		if strings.TrimSpace(title) == "" {
			return fmt.Errorf("title is required")
		}
		tasks, err := LoadTasks(*file)
		if err != nil {
			return err
		}
		updated, task, err := AddTask(tasks, title)
		if err != nil {
			return err
		}
		if err := SaveTasks(*file, updated); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "Added #%d: %s\n", task.ID, task.Title)
		return nil

	case "list":
		flags := flag.NewFlagSet("task-manager list", flag.ContinueOnError)
		flags.SetOutput(io.Discard)
		file := flags.String("file", defaultTasksFile, "JSON task file")
		status := flags.String("status", "all", "all, pending or done")
		search := flags.String("search", "", "only show tasks containing this text")
		sortBy := flags.String("sort", "", "sort by id, title or status")
		reverse := flags.Bool("reverse", false, "reverse the sort order")
		if err := flags.Parse(args[1:]); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				fmt.Fprintln(stdout, "Usage: task-manager list [--file tasks.json] [--status all|pending|done] [--search TEXT] [--sort id|title|status] [--reverse]")
				return nil
			}
			return err
		}
		if flags.NArg() > 0 {
			return fmt.Errorf("unexpected argument %q", flags.Arg(0))
		}
		if *reverse && *sortBy == "" {
			return fmt.Errorf("--reverse requires --sort")
		}
		tasks, err := LoadTasks(*file)
		if err != nil {
			return err
		}
		filtered, err := FilterTasks(tasks, *status)
		if err != nil {
			return err
		}
		if *search != "" {
			filtered, err = SearchTasks(filtered, *search)
			if err != nil {
				return err
			}
		}
		if *sortBy != "" {
			filtered, err = SortTasks(filtered, *sortBy, *reverse)
			if err != nil {
				return err
			}
		}
		if len(tasks) == 0 {
			fmt.Fprintln(stdout, "No tasks found.")
			return nil
		}
		if len(filtered) == 0 {
			fmt.Fprintln(stdout, "No matching tasks.")
		}
		doneCount := 0
		for _, task := range tasks {
			if task.Done {
				doneCount++
			}
		}
		for _, task := range filtered {
			mark := " "
			if task.Done {
				mark = "x"
			}
			fmt.Fprintf(stdout, "[%s] %d. %s\n", mark, task.ID, task.Title)
		}
		fmt.Fprintf(stdout, "%d of %d tasks done.\n", doneCount, len(tasks))
		return nil

	case "done":
		flags := flag.NewFlagSet("task-manager done", flag.ContinueOnError)
		flags.SetOutput(io.Discard)
		file := flags.String("file", defaultTasksFile, "JSON task file")
		if err := flags.Parse(args[1:]); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				fmt.Fprintln(stdout, "Usage: task-manager done [--file tasks.json] ID")
				return nil
			}
			return err
		}
		if flags.NArg() != 1 {
			return fmt.Errorf("done needs exactly one task id")
		}
		id, err := strconv.Atoi(flags.Arg(0))
		if err != nil {
			return fmt.Errorf("id must be a positive integer")
		}
		tasks, err := LoadTasks(*file)
		if err != nil {
			return err
		}
		updated, task, err := CompleteTask(tasks, id)
		if err != nil {
			return err
		}
		if err := SaveTasks(*file, updated); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "Completed #%d: %s\n", task.ID, task.Title)
		return nil

	case "reopen":
		flags := flag.NewFlagSet("task-manager reopen", flag.ContinueOnError)
		flags.SetOutput(io.Discard)
		file := flags.String("file", defaultTasksFile, "JSON task file")
		if err := flags.Parse(args[1:]); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				fmt.Fprintln(stdout, "Usage: task-manager reopen [--file tasks.json] ID")
				return nil
			}
			return err
		}
		if flags.NArg() != 1 {
			return fmt.Errorf("reopen needs exactly one task id")
		}
		id, err := strconv.Atoi(flags.Arg(0))
		if err != nil {
			return fmt.Errorf("id must be a positive integer")
		}
		tasks, err := LoadTasks(*file)
		if err != nil {
			return err
		}
		updated, task, err := ReopenTask(tasks, id)
		if err != nil {
			return err
		}
		if err := SaveTasks(*file, updated); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "Reopened #%d: %s\n", task.ID, task.Title)
		return nil

	case "remove":
		flags := flag.NewFlagSet("task-manager remove", flag.ContinueOnError)
		flags.SetOutput(io.Discard)
		file := flags.String("file", defaultTasksFile, "JSON task file")
		if err := flags.Parse(args[1:]); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				fmt.Fprintln(stdout, "Usage: task-manager remove [--file tasks.json] ID")
				return nil
			}
			return err
		}
		if flags.NArg() != 1 {
			return fmt.Errorf("remove needs exactly one task id")
		}
		id, err := strconv.Atoi(flags.Arg(0))
		if err != nil {
			return fmt.Errorf("id must be a positive integer")
		}
		tasks, err := LoadTasks(*file)
		if err != nil {
			return err
		}
		updated, task, err := RemoveTask(tasks, id)
		if err != nil {
			return err
		}
		if err := SaveTasks(*file, updated); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "Removed #%d: %s\n", task.ID, task.Title)
		return nil

	case "edit":
		flags := flag.NewFlagSet("task-manager edit", flag.ContinueOnError)
		flags.SetOutput(io.Discard)
		file := flags.String("file", defaultTasksFile, "JSON task file")
		if err := flags.Parse(args[1:]); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				fmt.Fprintln(stdout, "Usage: task-manager edit [--file tasks.json] ID TITLE")
				return nil
			}
			return err
		}
		if flags.NArg() < 2 {
			return fmt.Errorf("edit needs a task id and title")
		}
		id, err := strconv.Atoi(flags.Arg(0))
		if err != nil {
			return fmt.Errorf("id must be a positive integer")
		}
		title := strings.Join(flags.Args()[1:], " ")
		tasks, err := LoadTasks(*file)
		if err != nil {
			return err
		}
		updated, task, err := EditTask(tasks, id, title)
		if err != nil {
			return err
		}
		if err := SaveTasks(*file, updated); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "Updated #%d: %s\n", task.ID, task.Title)
		return nil

	case "clear":
		flags := flag.NewFlagSet("task-manager clear", flag.ContinueOnError)
		flags.SetOutput(io.Discard)
		file := flags.String("file", defaultTasksFile, "JSON task file")
		if err := flags.Parse(args[1:]); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				fmt.Fprintln(stdout, "Usage: task-manager clear [--file tasks.json]")
				return nil
			}
			return err
		}
		if flags.NArg() > 0 {
			return fmt.Errorf("unexpected argument %q", flags.Arg(0))
		}
		tasks, err := LoadTasks(*file)
		if err != nil {
			return err
		}
		updated, cleared := ClearDone(tasks)
		if cleared == 0 {
			fmt.Fprintln(stdout, "No completed tasks to clear.")
			return nil
		}
		if err := SaveTasks(*file, updated); err != nil {
			return err
		}
		noun := "tasks"
		if cleared == 1 {
			noun = "task"
		}
		fmt.Fprintf(stdout, "Cleared %d completed %s.\n", cleared, noun)
		return nil

	default:
		return fmt.Errorf("unknown command %q; use add, list, done, edit, reopen, remove or clear", args[0])
	}
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
