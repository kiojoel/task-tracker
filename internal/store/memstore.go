package store

import "task-tracker/internal/task"

type MemStore struct {
	tasks []task.Task
}

func (ms *MemStore) Load() ([]task.Task, error) {
	copySlice := make([]task.Task, len(ms.tasks))
	copy(copySlice, ms.tasks)
	return copySlice, nil
}

func (ms *MemStore) Save(tasks []task.Task) error {
	ms.tasks = make([]task.Task, len(tasks))
	copy(ms.tasks, tasks)
	return nil
}
