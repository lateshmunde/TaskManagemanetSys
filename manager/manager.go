package manager

import (
	"errors"
	"fmt"
	"task-management-system/storage"
	"task-management-system/task"
)

type Manager struct {
	tasks   map[int]*task.Task
	storage storage.Storage
}

func NewManager(s storage.Storage) (*Manager, error) {
	tm := &Manager{
		tasks:   make(map[int]*task.Task),
		storage: s,
	}

	loadedTasks, err := s.Load()
	if err != nil {
		return nil, err
	}

	for i := range loadedTasks {
		t := loadedTasks[i]
		tm.tasks[t.ID] = &t
	}

	return tm, nil
}

func (tm *Manager) saveAll() error {
	taskSlice := make([]task.Task, 0, len(tm.tasks))

	for _, t := range tm.tasks {
		taskSlice = append(taskSlice, *t)
	}

	return tm.storage.Save(taskSlice)
}

func (tm *Manager) AddTask(id int, title string) error {
	_, exists := tm.tasks[id]
	if exists {
		return errors.New("task ID already exists")
	}

	task, err := task.NewTask(id, title, false)
	if err != nil {
		return err
	}

	tm.tasks[id] = &task

	return tm.saveAll()
}

func (tm *Manager) CompleteTask(id int) error {
	t, ok := tm.tasks[id]
	if !ok {
		return errors.New("task not found")
	}

	t.Complete()
	return tm.saveAll()
}

func (tm *Manager) GetTask(id int) (*task.Task, error) {
	t, ok := tm.tasks[id]
	if !ok {
		return nil, errors.New("task not found")
	}
	return t, nil
}

func (tm *Manager) ListTasks() {
	if len(tm.tasks) == 0 {
		fmt.Println("No tasks available.")
		return
	}

	for _, t := range tm.tasks {
		fmt.Println(t)
	}
}
