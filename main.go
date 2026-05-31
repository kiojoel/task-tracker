package main

import (
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
	"task-tracker/internal/store"
	"task-tracker/internal/task"
	"time"
)

func main() {
	var priorityMap = map[string]task.Priority{
		"low":    task.Low,
		"medium": task.Medium,
		"high":   task.High,
	}

	var storage store.Store = store.FileStore{Path: "tasks.json"}

	tasks, err := storage.Load()
	if err != nil {
		fmt.Printf("Error loading tasks: %v\n", err)
		os.Exit(1)
	}

	if len(os.Args) < 2 {
		fmt.Println("Usage: task-tracker <command>")
		fmt.Println()
		fmt.Println("Commands:")
		fmt.Println("  add      Add a new task")
		fmt.Println("  list     List all tasks")
		fmt.Println("  done     Mark a task as done")
		fmt.Println("  undone   Mark a task as pending")
		fmt.Println("  update   Update a task title")
		fmt.Println("  delete   Delete a task")
		fmt.Println("  clear    Remove all completed tasks")
		fmt.Println("  reset    Mark all tasks as pending")
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "add":
		addCmd := flag.NewFlagSet("add", flag.ExitOnError)
		titleFlag := addCmd.String("title", "", "Task title")
		priorityFlag := addCmd.String("priority", "low", "Priority: low, medium, high")
		addCmd.Parse(os.Args[2:])

		if *titleFlag == "" {
			fmt.Println("Error: --title is required")
			addCmd.PrintDefaults()
			os.Exit(1)
		}

		prio, ok := priorityMap[strings.ToLower(*priorityFlag)]
		if !ok {
			fmt.Printf("Error: invalid priority '%s' (must be low, medium, or high)\n", *priorityFlag)
			os.Exit(1)
		}

		nextID := 1
		for _, t := range tasks {
			if t.ID >= nextID {
				nextID = t.ID + 1
			}
		}

		newTask := task.Task{
			ID:        nextID,
			Title:     *titleFlag,
			Done:      false,
			CreatedAt: time.Now(),
			Priority:  prio,
		}
		tasks = append(tasks, newTask)

		if err := storage.Save(tasks); err != nil {
			fmt.Printf("Error saving tasks: %v\n", err)
			os.Exit(1)
		}
		task.Print(tasks)
	case "list":
		listCmd := flag.NewFlagSet("list", flag.ExitOnError)
		statusFlag := listCmd.String("status", "all", "Filter: all, done, pending")
		sortFlag := listCmd.String("sort", "id", "Sort by: id, priority, date")
		listCmd.Parse(os.Args[2:])

		filtered := []task.Task{}
		switch *statusFlag {
		case "done":
			for _, t := range tasks {
				if t.Done {
					filtered = append(filtered, t)
				}
			}
		case "pending":
			for _, t := range tasks {
				if !t.Done {
					filtered = append(filtered, t)
				}
			}
		case "all":
			filtered = tasks
		default:
			fmt.Printf("Error: invalid status '%s'\n", *statusFlag)
			os.Exit(1)
		}

		switch *sortFlag {
		case "id":
			sort.Slice(filtered, func(i, j int) bool {
				return filtered[i].ID < filtered[j].ID
			})
		case "priority":
			sort.Slice(filtered, func(i, j int) bool {
				// Higher priority value (High=2) should come first -> descending
				return filtered[i].Priority > filtered[j].Priority
			})
		case "date":
			sort.Slice(filtered, func(i, j int) bool {
				return filtered[i].CreatedAt.Before(filtered[j].CreatedAt)
			})
		default:
			fmt.Printf("Error: invalid sort field '%s'\n", *sortFlag)
			os.Exit(1)
		}
		task.Print(filtered)

	case "done":
		doneCmd := flag.NewFlagSet("done", flag.ExitOnError)
		idPtr := doneCmd.Int("id", 0, "Task ID to mark as done")
		doneCmd.Parse(os.Args[2:])

		id := *idPtr
		if id == 0 {
			fmt.Println("Error: --id is required and must be non-zero")
			doneCmd.PrintDefaults()
			os.Exit(1)
		}
		found := false
		for i := range tasks {
			if tasks[i].ID == id {
				if tasks[i].Done {
					fmt.Printf("Task %d is already completed.\n", id)
					os.Exit(0)
				}
				tasks[i].Done = true
				found = true
				break
			}
		}
		if !found {
			fmt.Printf("Error: task with ID %d not found\n", id)
			os.Exit(1)
		}

		if err := storage.Save(tasks); err != nil {
			fmt.Printf("Error saving tasks: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Task %d marked as done.\n", id)
		fmt.Println("Updated tasks:")
		task.Print(tasks)

	case "delete":
		delCmd := flag.NewFlagSet("delete", flag.ExitOnError)
		idPtr := delCmd.Int("id", 0, "Task ID to delete")
		delCmd.Parse(os.Args[2:])

		id := *idPtr
		if id == 0 {
			fmt.Println("Error: --id is required and must be non-zero")
			delCmd.PrintDefaults()
			os.Exit(1)
		}

		newTasks := []task.Task{}
		found := false
		for _, t := range tasks {
			if t.ID == id {
				found = true
				continue
			}
			newTasks = append(newTasks, t)
		}
		if !found {
			fmt.Printf("Error: task with ID %d not found\n", id)
			os.Exit(1)
		}
		tasks = newTasks

		if err := storage.Save(tasks); err != nil {
			fmt.Printf("Error saving tasks: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Task %d deleted.\n", id)
		fmt.Println("Updated tasks:")
		task.Print(tasks)

	case "update":
		updateCmd := flag.NewFlagSet("update", flag.ExitOnError)
		idPtr := updateCmd.Int("id", 0, "Task ID to update")
		titlePtr := updateCmd.String("title", "", "New task title")
		updateCmd.Parse(os.Args[2:])

		id := *idPtr
		title := *titlePtr
		if id == 0 {
			fmt.Println("Error: --id is required and must be non-zero")
			updateCmd.PrintDefaults()
			os.Exit(1)
		}
		if title == "" {
			fmt.Println("Error: --title is required and cannot be empty")
			updateCmd.PrintDefaults()
			os.Exit(1)
		}

		found := false
		for i := range tasks {
			if tasks[i].ID == id {
				tasks[i].Title = title
				found = true
				break
			}
		}

		if !found {
			fmt.Printf("Error: task with ID %d not found\n", id)
			os.Exit(1)
		}

		if err := storage.Save(tasks); err != nil {
			fmt.Printf("Error saving tasks: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Task %d updated.\n", id)
		fmt.Println("Updated tasks:")
		task.Print(tasks)

	case "undone":
		undoneCmd := flag.NewFlagSet("undone", flag.ExitOnError)
		idPtr := undoneCmd.Int("id", 0, "Task ID to mark as pending")
		undoneCmd.Parse(os.Args[2:])

		id := *idPtr
		if id == 0 {
			fmt.Println("Error: --id is required and must be non-zero")
			undoneCmd.PrintDefaults()
			os.Exit(1)
		}
		found := false
		for i := range tasks {
			if tasks[i].ID == id {
				found = true
				if !tasks[i].Done {
					fmt.Printf("Task %d is already pending.\n", id)
					os.Exit(0)
				}
				tasks[i].Done = false
				break
			}
		}
		if !found {
			fmt.Printf("Error: task with ID %d not found\n", id)
			os.Exit(1)
		}

		if err := storage.Save(tasks); err != nil {
			fmt.Printf("Error saving tasks: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Task %d marked as pending.\n", id)
		fmt.Println("Updated tasks:")
		task.Print(tasks)

	case "clear":
		clearCmd := flag.NewFlagSet("clear", flag.ExitOnError)
		clearCmd.Parse(os.Args[2:])

		originalCount := len(tasks)
		newTasks := []task.Task{}
		for _, t := range tasks {
			if !t.Done {
				newTasks = append(newTasks, t)
			}
		}

		removed := originalCount - len(newTasks)
		if removed == 0 {
			fmt.Println("No completed tasks to clear.")
			os.Exit(0)
		}
		tasks = newTasks
		if err := storage.Save(tasks); err != nil {
			fmt.Printf("Error saving tasks: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Cleared %d completed task(s).\n", removed)
		fmt.Println("Updated tasks:")
		task.Print(tasks)

	case "reset":
		resetCmd := flag.NewFlagSet("reset", flag.ExitOnError)
		resetCmd.Parse(os.Args[2:])

		changed := 0
		for i := range tasks {
			if tasks[i].Done {
				tasks[i].Done = false
				changed++
			}
		}

		if changed == 0 {
			fmt.Printf("All tasks are already pending.")
			os.Exit(0)
		}

		if err := storage.Save(tasks); err != nil {
			fmt.Printf("Error saving tasks: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Reset %d task(s) to pending.\n", changed)
		fmt.Println("Updated tasks:")
		task.Print(tasks)

	default:
		fmt.Printf("unknown command: %s\n", command)
		os.Exit(1)
	}

}
