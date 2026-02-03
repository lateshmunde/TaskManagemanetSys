package storage

import "task-management-system/task"

type Storage interface {
	Load() ([]task.Task, error)
	Save([]task.Task) error
}
