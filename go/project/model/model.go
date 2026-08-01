package model

import (
	"errors"
	"strings"
)

type TaskItem struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
	Priority  int    `json:"priority"`
	CreatedAt int64  `json:"created_at"`
}

type ParsedTaskItem struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Completed string `json:"completed"`
	Priority  string `json:"priority"`
	CreatedAt string `json:"created_at"`
}

func (t *TaskItem) MarkCompleted() {
	t.Completed = true
}

func (t *TaskItem) UpdateTitle(title string) error {
	title = strings.TrimSpace(title)

	if title == "" {
		return errors.New("任务标题不能为空")
	}

	t.Title = title
	return nil
}

func (t TaskItem) DisplayStatus() string {
	if t.Completed {
		return "已完成"
	}
	return "未完成"
}

func (t TaskItem) PriorityText() string {
	switch t.Priority {
	case 1:
		return "高优先级"
	case 2:
		return "中优先级"
	case 3:
		return "低优先级"
	}
	return ""
}
