package store

import (
	"encoding/json"
	"os"

	"task-tracker/internal/task"
)

type FileStore struct {
	Path string
}

func (fs FileStore) Load() ([]task.Task, error) {
	data, err := os.ReadFile(fs.Path)
	if err != nil {
		if os.IsNotExist(err) {
			return []task.Task{}, nil
		}
		return nil, err
	}
	var tasks []task.Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

func (fs FileStore) Save(tasks []task.Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(fs.Path, data, 0644)
}
