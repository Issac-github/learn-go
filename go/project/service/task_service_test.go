package service

import (
	"testing"

	modellib "learn-languages/project/model"
)

type memoryStorage struct {
	tasks []modellib.TaskItem
}

func (m *memoryStorage) Load() ([]modellib.TaskItem, error) {
	return append([]modellib.TaskItem(nil), m.tasks...), nil
}

func (m *memoryStorage) Save(tasks []modellib.TaskItem) error {
	m.tasks = append([]modellib.TaskItem(nil), tasks...)
	return nil
}

func TestFilterEditAndStats(t *testing.T) {
	store := &memoryStorage{tasks: []modellib.TaskItem{
		{ID: "1", Title: "学习 Go", Priority: 1, CreatedAt: 100},
		{ID: "2", Title: "写测试", Priority: 2, Completed: true, CreatedAt: 200},
	}}
	service, err := NewTask(store)
	if err != nil {
		t.Fatalf("NewTask() error = %v", err)
	}

	completed := service.FilterTasks(FilterCompleted)
	if len(completed) != 1 || completed[0].ID != "2" {
		t.Fatalf("FilterTasks(FilterCompleted) = %+v", completed)
	}
	completed[0].Title = "修改副本"
	if service.TaskList[1].Title != "写测试" {
		t.Fatal("FilterTasks 修改了原始切片")
	}

	title := "深入学习 Go"
	priority := 3
	if err := service.EditTask("1", &title, &priority); err != nil {
		t.Fatalf("EditTask() error = %v", err)
	}
	if service.TaskList[0].Title != title || service.TaskList[0].Priority != priority {
		t.Fatalf("EditTask() result = %+v", service.TaskList[0])
	}
	if service.TaskList[0].CreatedAt != 100 {
		t.Fatalf("EditTask() changed CreatedAt to %d", service.TaskList[0].CreatedAt)
	}

	if err := service.FinishTask("1"); err != nil {
		t.Fatalf("FinishTask() error = %v", err)
	}
	stats := service.AnalyzeTask()
	if stats["总任务数量"] != 2 || stats["已完成数量"] != 2 || stats["未完成数量"] != 0 {
		t.Fatalf("AnalyzeTask() = %+v", stats)
	}
}

func TestMissingTaskReturnsError(t *testing.T) {
	service, err := NewTask(&memoryStorage{})
	if err != nil {
		t.Fatalf("NewTask() error = %v", err)
	}
	if err := service.FinishTask("missing"); err == nil {
		t.Fatal("FinishTask() expected an error")
	}
	if err := service.DeleteTask("missing"); err == nil {
		t.Fatal("DeleteTask() expected an error")
	}
}
