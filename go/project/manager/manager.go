package manager

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	modellib "learn-languages/project/model"
	servicelib "learn-languages/project/service"
	utillib "learn-languages/project/util"
)

type Manager struct {
	task  *servicelib.TaskService
	input *bufio.Scanner
}

func NewManager(task *servicelib.TaskService, input *bufio.Scanner) *Manager {
	return &Manager{task: task, input: input}
}

func (m *Manager) readLine(prompt string) (string, error) {
	fmt.Print(prompt)
	if !m.input.Scan() {
		if err := m.input.Err(); err != nil {
			return "", err
		}
		return "", io.EOF
	}
	return strings.TrimSpace(m.input.Text()), nil
}

func (m *Manager) readInt(prompt string) (int, error) {
	text, err := m.readLine(prompt)
	if err != nil {
		return 0, err
	}
	value, err := strconv.Atoi(text)
	if err != nil {
		return 0, errors.New("请输入整数")
	}
	return value, nil
}

func (m *Manager) AddTask() error {
	title, err := m.readLine("请输入主题: ")
	if err != nil {
		return err
	}
	priority, err := m.readInt("请输入优先级（1 高、2 中、3 低）: ")
	if err != nil {
		return err
	}
	if !utillib.ValidateTitle(title) || !utillib.ValidatePriority(priority) {
		return errors.New("标题不能为空，优先级必须是 1 至 3")
	}

	id, err := utillib.GenerateTaskId()
	if err != nil {
		return fmt.Errorf("生成 ID 失败: %w", err)
	}
	_, err = m.task.AddTask(modellib.TaskItem{
		ID:        id,
		Title:     title,
		Priority:  priority,
		Completed: false,
		CreatedAt: utillib.GenerateTaskTime(),
	})
	if err != nil {
		return fmt.Errorf("添加任务失败: %w", err)
	}
	return nil
}

func (m *Manager) printTasks(tasks []modellib.TaskItem) {
	if len(tasks) == 0 {
		fmt.Println("没有符合条件的任务")
		return
	}

	writer := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(writer, "ID\t状态\t优先级\t标题\t创建时间")
	for _, item := range tasks {
		fmt.Fprintf(
			writer,
			"%s\t%s\t%s\t%s\t%s\n",
			item.ID,
			item.DisplayStatus(),
			item.PriorityText(),
			item.Title,
			time.UnixMilli(item.CreatedAt).Format("2006-01-02 15:04:05"),
		)
	}
	_ = writer.Flush()
}

func (m *Manager) ListTask() error {
	fmt.Println("1. 查看全部")
	fmt.Println("2. 查看未完成")
	fmt.Println("3. 查看已完成")
	fmt.Println("4. 查看高优先级")

	choice, err := m.readInt("请选择筛选方式: ")
	if err != nil {
		return err
	}

	var filter servicelib.TaskFilter
	switch choice {
	case 1:
		filter = servicelib.FilterAll
	case 2:
		filter = servicelib.FilterIncomplete
	case 3:
		filter = servicelib.FilterCompleted
	case 4:
		filter = servicelib.FilterHighPriority
	default:
		return errors.New("无效的筛选选项")
	}
	m.printTasks(m.task.FilterTasks(filter))
	return nil
}

func (m *Manager) FinishTask() error {
	tasks := m.task.ListTask()
	if len(tasks) == 0 {
		return errors.New("当前无任务")
	}
	m.printTasks(tasks)

	id, err := m.readLine("请输入 ID: ")
	if err != nil {
		return err
	}
	if id == "" {
		return errors.New("ID 不能为空")
	}
	return m.task.FinishTask(id)
}

func (m *Manager) EditTask() error {
	tasks := m.task.ListTask()
	if len(tasks) == 0 {
		return errors.New("当前无任务")
	}
	m.printTasks(tasks)

	id, err := m.readLine("请输入 ID: ")
	if err != nil {
		return err
	}
	if id == "" {
		return errors.New("ID 不能为空")
	}
	titleText, err := m.readLine("请输入新标题（直接回车保持不变）: ")
	if err != nil {
		return err
	}
	priorityText, err := m.readLine("请输入新优先级 1-3（直接回车保持不变）: ")
	if err != nil {
		return err
	}

	var title *string
	if titleText != "" {
		title = &titleText
	}
	var priority *int
	if priorityText != "" {
		value, err := strconv.Atoi(priorityText)
		if err != nil || !utillib.ValidatePriority(value) {
			return errors.New("优先级必须是 1 至 3")
		}
		priority = &value
	}
	if title == nil && priority == nil {
		return errors.New("标题和优先级至少修改一项")
	}
	return m.task.EditTask(id, title, priority)
}

func (m *Manager) DeleteTask() error {
	tasks := m.task.ListTask()
	if len(tasks) == 0 {
		return errors.New("当前无任务")
	}
	m.printTasks(tasks)

	id, err := m.readLine("请输入 ID: ")
	if err != nil {
		return err
	}
	if id == "" {
		return errors.New("ID 不能为空")
	}
	return m.task.DeleteTask(id)
}

func (m *Manager) AnalyzeTask() {
	stats := m.task.AnalyzeTask()
	fmt.Printf("总任务数：%v\n", stats["总任务数量"])
	fmt.Printf("已完成：%v\n", stats["已完成数量"])
	fmt.Printf("未完成：%v\n", stats["未完成数量"])
	fmt.Printf("完成率：%v\n", stats["完成率"])
	fmt.Printf("高优先级任务：%v\n", stats["高优先级数量"])
	fmt.Printf("优先级统计：%v\n", stats["不同优先级数量"])
}

func (m *Manager) CheckAllTasks() {
	if len(m.task.ListTask()) == 0 {
		fmt.Println("当前无任务")
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	for _, result := range m.task.CheckAllTasks(ctx) {
		fmt.Println(result)
	}
}
