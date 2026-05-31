package store

import (
	"task-tracker/internal/task"
)

type Store interface {
	Load() ([]task.Task, error)
	Save(tasks []task.Task) error
}
