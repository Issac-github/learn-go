package manager

import (
	"context"
	"errors"
	"fmt"
	modellib "learn-languages/project/model"
	servicelib "learn-languages/project/service"
	utillib "learn-languages/project/util"
	"time"
)

type Manager struct {
	task *servicelib.TaskService
}

func NewManager(task *servicelib.TaskService) *Manager {
	return &Manager{
		task: task,
	}
}

func (m *Manager) AddTask() error {
	var title string
	fmt.Print("请输入主题: ")
	fmt.Scan(&title)

	var priority int
	fmt.Print("请输入优先级: ")
	if _, err := fmt.Scan(&priority); err != nil {
		return fmt.Errorf("优先级必须是整数")
	}

	if !utillib.ValidatePriority(priority) || !utillib.ValidateTitle(title) {
		return errors.New("参数不合法")
	}

	id, err := utillib.GenerateTaskId()
	if err != nil {
		fmt.Printf("生成ID失败, %v\n", err)
		return errors.New("生成ID失败")
	}
	createdAt := utillib.GenerateTaskTime()

	_, err = m.task.AddTask(modellib.TaskItem{
		ID:        id,
		Title:     title,
		Priority:  priority,
		Completed: false,
		CreatedAt: createdAt,
	})
	if err != nil {
		fmt.Printf("添加task失败, %v\n", err)
		return fmt.Errorf("添加task失败")
	}
	return nil
}

func (m *Manager) ListTask() {
	list := m.task.ListTask()
	fmt.Printf("当前所有task: %+v\n", list)
}

func (m *Manager) ListParsedTask() {
	list := m.task.ListParsedTask()
	fmt.Printf("当前所有task: %+v\n", list)
}

func (m *Manager) FinishTask() {
	list := m.task.ListTask()
	if len(list) == 0 {
		fmt.Println("当前无任务")
		return
	}
	var id string
	fmt.Print("请输入ID: ")
	fmt.Scan(&id)

	err := m.task.FinishTask(id)
	if err != nil {
		fmt.Printf("完成task失败, %v\n", err)
	}
}

func (m *Manager) EditTask() error {
	m.ListTask()
	list := m.task.ListTask()
	if len(list) == 0 {
		fmt.Println("当前无任务")
		return nil
	}

	var id string
	fmt.Print("请输入ID: ")
	fmt.Scan(&id)

	var title string
	fmt.Print("请输入主题: ")
	fmt.Scan(&title)

	var completed bool
	fmt.Print("请输入状态: ")
	_, err := fmt.Scan(&completed)

	var priority int
	fmt.Print("请输入优先级: ")
	if _, err := fmt.Scan(&priority); err != nil {
		return fmt.Errorf("优先级必须是整数")
	}

	if err != nil || !utillib.ValidatePriority(priority) || !utillib.ValidateTitle(title) {
		return fmt.Errorf("参数不合法")
	}

	newTask := modellib.TaskItem{
		ID:        id,
		Title:     title,
		Completed: completed,
		Priority:  priority,
	}

	err = m.task.EditTask(id, newTask)
	if err != nil {
		return err
	}
	return nil
}

func (m *Manager) DeleteTask() {
	m.ListTask()
	list := m.task.ListTask()
	if len(list) == 0 {
		fmt.Println("当前无任务")
		return
	}

	var id string
	fmt.Print("请输入ID: ")
	fmt.Scan(&id)

	err := m.task.DeleteTask(id)
	if err != nil {
		fmt.Printf("删除task失败, %v\n", err)
	}
}

func (m *Manager) AnalyzeTask() {
	value := m.task.AnalyzeTask()
	fmt.Printf("%+v\n", value)

}
func (m *Manager) CheckAllTasks() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)

	defer cancel()
	value := m.task.CheckAllTasks(ctx)
	for _, result := range value {
		fmt.Println(result)
	}

}
