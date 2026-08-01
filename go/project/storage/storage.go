package storage

import (
	"encoding/json"
	"fmt"
	"os"

	modellib "learn-languages/project/model"
)

type TaskStorage interface {
	Load() ([]modellib.TaskItem, error)
	Save(tasks []modellib.TaskItem) error
}

type JSONStorage struct {
	Filename string
}

func NewJSONStorage() *JSONStorage {
	storage := JSONStorage{
		Filename: "./storage/task.json",
	}
	return &storage
}

func (j *JSONStorage) Load() ([]modellib.TaskItem, error) {
	data, err := os.ReadFile(j.Filename)

	if err != nil {
		if os.IsNotExist(err) {
			if err := os.WriteFile(j.Filename, []byte("[]"), 0644); err != nil {
				return nil, err
			}
			return []modellib.TaskItem{}, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return []modellib.TaskItem{}, nil
	}

	var taskList []modellib.TaskItem
	err = json.Unmarshal(data, &taskList)
	if err != nil {
		return nil, err
	}
	return taskList, nil
}

func (j *JSONStorage) Save(list []modellib.TaskItem) error {
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	err = os.WriteFile(j.Filename, data, 0644)
	if err != nil {
		return fmt.Errorf("写入文件失败：%w", err)
	}
	return nil
}
