# Go 任务管理器

一个用于练习 Go 数据类型、结构体、JSON、接口和并发的命令行任务管理器。

## 运行

```bash
go run .
```

任务默认保存在 `storage/task.json`。

## 功能

- 添加任务并校验标题、优先级
- 筛选全部、未完成、已完成或高优先级任务
- 按 ID 完成、独立修改标题/优先级、删除任务
- 统计完成率和各优先级数量
- 使用 goroutine、单双向 channel、WaitGroup 和 context 并发检查任务
- 通过 `TaskStorage` 接口隔离业务逻辑与 JSON 存储

## 验证

```bash
go test ./...
go test -race ./...
go vet ./...
```
