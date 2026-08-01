package menu

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	managerlib "learn-languages/project/manager"
	servicelib "learn-languages/project/service"
	storagelib "learn-languages/project/storage"
)

type MenuItem struct {
	ID   int
	Text string
}

var menuList = []MenuItem{
	{ID: 1, Text: "添加任务"},
	{ID: 2, Text: "查看/筛选任务"},
	{ID: 3, Text: "完成任务"},
	{ID: 4, Text: "修改任务"},
	{ID: 5, Text: "删除任务"},
	{ID: 6, Text: "查看统计"},
	{ID: 7, Text: "并发检查所有任务"},
	{ID: 0, Text: "退出"},
}

type Menu struct{}

func (m *Menu) ShowMenu() {
	fmt.Println("====== Go 任务管理器 ======")
	for _, item := range menuList {
		fmt.Printf("%d. %s\n", item.ID, item.Text)
	}
	fmt.Println("")
}

func (m *Menu) GetUserInput() {
	input := bufio.NewScanner(os.Stdin)
	jsonStorage := storagelib.NewJSONStorage("./storage/task.json")
	task, err := servicelib.NewTask(jsonStorage)
	if err != nil {
		fmt.Println("加载失败：", err)
		return
	}
	manager := managerlib.NewManager(task, input)
	for {
		m.ShowMenu()
		fmt.Print("请输入操作选项: ")
		if !input.Scan() {
			if err := input.Err(); err != nil {
				fmt.Println("读取输入失败：", err)
			}
			return
		}
		choice, err := strconv.Atoi(strings.TrimSpace(input.Text()))
		if err != nil {
			fmt.Println("请输入 0 至 7 的整数")
			continue
		}

		switch choice {
		case 0:
			fmt.Println("已退出")
			return
		case 1:
			if err := manager.AddTask(); err != nil {
				fmt.Println("添加失败：", err)
			} else {
				fmt.Println("任务添加成功")
			}
		case 2:
			if err := manager.ListTask(); err != nil {
				fmt.Println("查看失败：", err)
			}
		case 3:
			if err := manager.FinishTask(); err != nil {
				fmt.Println("完成任务失败：", err)
			} else {
				fmt.Println("任务已完成")
			}
		case 4:
			if err := manager.EditTask(); err != nil {
				fmt.Println("修改失败：", err)
			} else {
				fmt.Println("任务修改成功")
			}
		case 5:
			if err := manager.DeleteTask(); err != nil {
				fmt.Println("删除失败：", err)
			} else {
				fmt.Println("任务删除成功")
			}
		case 6:
			manager.AnalyzeTask()
		case 7:
			manager.CheckAllTasks()
		default:
			fmt.Println("请输入 0 至 7 的整数")
		}
		fmt.Println()
	}
}
