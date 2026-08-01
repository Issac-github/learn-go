package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	modellib "learn-languages/project/model"
)

type TaskStorage interface {
	Load() ([]modellib.TaskItem, error)
	Save(tasks []modellib.TaskItem) error
}

type JSONStorage struct {
	Filename string
}

const DefaultTaskFile = "./storage/task.json"

var _ TaskStorage = (*JSONStorage)(nil)

func NewJSONStorage(filename string) *JSONStorage {
	if filename == "" {
		filename = DefaultTaskFile
	}
	return &JSONStorage{Filename: filename}
}

func (j *JSONStorage) ensureDirectory() error {
	return os.MkdirAll(filepath.Dir(j.Filename), 0755)
}

func (j *JSONStorage) Load() ([]modellib.TaskItem, error) {
	if err := j.ensureDirectory(); err != nil {
		return nil, fmt.Errorf("创建数据目录失败：%w", err)
	}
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
	if err := json.Unmarshal(data, &taskList); err != nil {
		return nil, fmt.Errorf("解析任务文件失败：%w", err)
	}
	return taskList, nil
}

func (j *JSONStorage) Save(list []modellib.TaskItem) error {
	if err := j.ensureDirectory(); err != nil {
		return fmt.Errorf("创建数据目录失败：%w", err)
	}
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
