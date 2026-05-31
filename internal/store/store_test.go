package store

import (
	"task-tracker/internal/task"
	"testing"
)

func TestAddTask(t *testing.T) {
	ms := &MemStore{}

	tasks := []task.Task{
		{ID: 1, Title: "buy milk", Done: false},
	}

	err := ms.Save(tasks)
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	loaded, err := ms.Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if len(loaded) != 1 {
		t.Errorf("Expected 1 task, got %d", len(loaded))
	}

	if loaded[0].Title != "buy milk" {
		t.Errorf("Expected title 'buy milk', got '%s'", loaded[0].Title)
	}

}

func TestDoneTask(t *testing.T) {
	ms := &MemStore{}

	tasks := []task.Task{
		{ID: 1, Title: "read book", Done: false},
	}
	if err := ms.Save(tasks); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	loaded, err := ms.Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	loaded[0].Done = true

	if err := ms.Save(loaded); err != nil {
		t.Fatalf("Save after modification failed: %v", err)
	}

	final, err := ms.Load()
	if err != nil {
		t.Fatalf("Final load failed: %v", err)
	}

	if !final[0].Done {
		t.Errorf("Expected Done=true, got false")
	}
}

func TestDeleteTask(t *testing.T) {
	ms := &MemStore{}

	tasks := []task.Task{
		{ID: 1, Title: "buy milk", Done: false},
		{ID: 2, Title: "read book", Done: false},
	}
	if err := ms.Save(tasks); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	loaded, err := ms.Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	newSlice := []task.Task{}
	for _, tsk := range loaded {
		if tsk.ID != 2 {
			newSlice = append(newSlice, tsk)
		}
	}

	if err := ms.Save(newSlice); err != nil {
		t.Fatalf("Save after delete failed: %v", err)
	}

	final, err := ms.Load()
	if err != nil {
		t.Fatalf("Final load failed: %v", err)
	}

	if len(final) != 1 {
		t.Errorf("Expected 1 task after delete, got %d", len(final))
	}
	if final[0].ID != 1 {
		t.Errorf("Expected remaining task ID=1, got %d", final[0].ID)
	}
}
