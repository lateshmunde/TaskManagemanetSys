package storage

import (
	"encoding/json"
	"io"
	"os"
	"task-management-system/task"
)

type FileStorage struct {
	FileName string
}

func (filestorage *FileStorage) Save(tasks []task.Task) error {
	jsonContent, err := json.Marshal(tasks)
	if err != nil {
		return err
	}

	return os.WriteFile(filestorage.FileName, jsonContent, 0644)
}

func (fileStorage *FileStorage) Load() ([]task.Task, error) {
	file, err := os.Open(fileStorage.FileName)
	if err != nil {
		return []task.Task{}, nil
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}

	if len(data) == 0 {
		return []task.Task{}, nil
	}

	var tasks []task.Task
	err = json.Unmarshal(data, &tasks)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}
