package menu

import (
	"fmt"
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
	{ID: 2, Text: "查看全部任务"},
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
	m.ShowMenu()
	jsonStorage := storagelib.NewJSONStorage()
	task, err := servicelib.NewTask(jsonStorage)
	if err != nil {
		fmt.Println("加载失败")
		return
	}
	manager := managerlib.NewManager(task)
	for {
		var choice int
		fmt.Print("请输入操作选项: ")
		fmt.Scan(&choice)

		switch choice {
		case 0:
			return
		case 1:
			if err := manager.AddTask(); err != nil {
				fmt.Println("添加失败：", err)
			}
		case 2:
			manager.ListParsedTask()
		case 3:
			manager.FinishTask()
		case 4:
			if err := manager.EditTask(); err != nil {
				fmt.Println("修改失败：", err)
			}
		case 5:
			manager.DeleteTask()
		case 6:
			manager.AnalyzeTask()
		case 7:
			manager.CheckAllTasks()
		default:
			fmt.Println("未支持该工具")
		}
	}

}
