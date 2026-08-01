package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	modellib "learn-languages/project/model"
	storagelib "learn-languages/project/storage"
)

type TaskService struct {
	TaskList []modellib.TaskItem
	storage  storagelib.TaskStorage
}

type TaskFilter int

const (
	FilterAll TaskFilter = iota
	FilterIncomplete
	FilterCompleted
	FilterHighPriority
)

func NewTask(storage storagelib.TaskStorage) (*TaskService, error) {
	taskList, err := storage.Load()
	if err != nil {
		return nil, err
	}
	task := &TaskService{
		TaskList: taskList,
		storage:  storage,
	}
	return task, nil
}

func (t *TaskService) ListTask() []modellib.TaskItem {
	return append([]modellib.TaskItem(nil), t.TaskList...)
}

func (t *TaskService) FilterTasks(filter TaskFilter) []modellib.TaskItem {
	filtered := make([]modellib.TaskItem, 0)

	for _, item := range t.TaskList {
		matches := false
		switch filter {
		case FilterAll:
			matches = true
		case FilterIncomplete:
			matches = !item.Completed
		case FilterCompleted:
			matches = item.Completed
		case FilterHighPriority:
			matches = item.Priority == 1
		}

		if matches {
			filtered = append(filtered, item)
		}
	}

	return filtered
}

func (t *TaskService) ListParsedTask() []modellib.ParsedTaskItem {
	var pl []modellib.ParsedTaskItem
	for _, item := range t.TaskList {
		var newTask modellib.ParsedTaskItem
		newTask.Completed = item.DisplayStatus()
		newTask.ID = item.ID
		newTask.CreatedAt = time.UnixMilli(item.CreatedAt).Format("2006-01-02 15:04:05")
		newTask.Title = item.Title
		newTask.Priority = item.PriorityText()
		pl = append(pl, newTask)
	}
	return pl
}

func (t *TaskService) AddTask(task modellib.TaskItem) ([]modellib.TaskItem, error) {
	t.TaskList = append(t.TaskList, task)
	err := t.storage.Save(t.TaskList)
	if err != nil {
		return nil, err
	}
	return t.TaskList, nil
}

func (t *TaskService) FinishTask(id string) error {
	for index := range t.TaskList {
		if t.TaskList[index].ID == id {
			t.TaskList[index].MarkCompleted()
			err := t.storage.Save(t.TaskList)
			if err != nil {
				return err
			}
			return nil
		}
	}
	return fmt.Errorf("没有找到任务: %s", id)
}

func (t *TaskService) DeleteTask(id string) error {
	for index := range t.TaskList {
		if t.TaskList[index].ID == id {
			t.TaskList = append(t.TaskList[:index], t.TaskList[index+1:]...)
			err := t.storage.Save(t.TaskList)
			if err != nil {
				return err
			}
			return nil
		}

	}
	return fmt.Errorf("没有找到任务: %s", id)
}

func (t *TaskService) EditTask(id string, title *string, priority *int) error {
	for index := range t.TaskList {
		if t.TaskList[index].ID == id {
			if title != nil {
				if err := t.TaskList[index].UpdateTitle(*title); err != nil {
					return err
				}
			}

			if priority != nil {
				if *priority < 1 || *priority > 3 {
					return fmt.Errorf("优先级必须是 1 至 3")
				}
				t.TaskList[index].Priority = *priority
			}

			err := t.storage.Save(t.TaskList)
			if err != nil {
				return err
			}
			return nil
		}

	}
	return fmt.Errorf("没有找到任务: %s", id)
}

func (t *TaskService) AnalyzeTask() map[string]interface{} {
	total := len(t.TaskList)
	totalFinished := 0
	highPriority := 0
	priorityMap := make(map[string]int)

	for _, item := range t.TaskList {
		if item.Completed {
			totalFinished++
		}
		if item.Priority == 1 {
			highPriority++
		}
		key := fmt.Sprintf("优先级%d", item.Priority)
		priorityMap[key]++
	}
	rate := 0.0
	if total > 0 {
		rate = float64(totalFinished) / float64(total) * 100
	}

	return map[string]any{
		"总任务数量":   total,
		"已完成数量":   totalFinished,
		"未完成数量":   total - totalFinished,
		"高优先级数量":  highPriority,
		"完成率":     fmt.Sprintf("%.2f%%", rate),
		"不同优先级数量": priorityMap,
	}
}

func (t *TaskService) CheckTask(ctx context.Context, ch chan<- string, task modellib.TaskItem) {
	select {
	case <-ctx.Done():
		ch <- fmt.Sprintf("任务 %s 检查被取消", task.ID)
	case <-time.After(500 * time.Millisecond): // 模拟任务检查耗时
		ch <- fmt.Sprintf("任务 %s 检查", task.ID)
	}
}

func (t *TaskService) CollectTaskCheckResult(ch <-chan string) []string {
	var output []string

	for result := range ch {
		output = append(output, result)
	}

	return output
}

func (t *TaskService) CheckAllTasks(ctx context.Context) []string {
	length := len(t.TaskList)
	ch := make(chan string, length)
	var wg sync.WaitGroup
	for _, task := range t.TaskList {
		wg.Add(1)
		go func(task modellib.TaskItem) {
			defer wg.Done()
			t.CheckTask(ctx, ch, task)
		}(task)
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	return t.CollectTaskCheckResult(ch)
}
