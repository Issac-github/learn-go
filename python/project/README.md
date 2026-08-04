# Python 记账本

一个使用 Python 标准库实现的命令行记账程序，用来练习列表、字典、条件判断、循环、函数、异常处理、JSON、类、模块和类型标注。

## 功能

- 添加收入和支出记录
- 自动生成记录 ID
- 校验金额、分类、类型和日期
- 日期留空时自动使用当天日期
- 按 ID 或日期展示记录
- 按类型、分类、日期或来源查询记录
- 统计收入、支出、结余、最大支出和分类支出
- 删除记录前确认
- 修改后自动保存到 JSON 文件
- 处理文件不存在和 JSON 格式错误
- 并发同步银行、微信和支付宝模拟账单
- 对外部同步请求进行超时处理
- 使用外部交易 ID 避免重复导入

## 环境要求

- Python 3.10 或更高版本
- Poetry（可选）

项目只使用 Python 标准库，不需要安装第三方运行依赖。

## 运行

进入项目目录：

```bash
cd python/project
```

使用 Poetry：

```bash
poetry install
poetry run python main.py
```

也可以直接使用 Python 3.10 或更高版本：

```bash
python3 main.py
```

## 菜单

```text
1: 添加记录
2: 查看全部记录
3: 查询记录
4: 查看统计
5: 删除记录
6: 异步同步外部账单
0: 退出
```

## 项目结构

```text
project/
├── main.py
├── models/
│   ├── __init__.py
│   └── record.py
├── services/
│   ├── __init__.py
│   ├── record_service.py
│   └── sync_service.py
├── utils/
│   ├── __init__.py
│   └── file_utils.py
├── data/
│   └── records.json
├── tests/
│   ├── test_file_utils.py
│   ├── test_record.py
│   ├── test_record_service.py
│   └── test_sync_service.py
├── pyproject.toml
└── README.md
```

各模块职责：

- `models/record.py`：定义 `Record` 数据模型以及对象与字典的转换。
- `services/record_service.py`：添加、展示、查询、统计和删除记录。
- `services/sync_service.py`：外部账单同步功能。
- `utils/file_utils.py`：读取和保存 JSON 数据。
- `main.py`：处理菜单、用户输入和程序入口。

## 测试

项目使用 Python 标准库中的 `unittest`：

```bash
poetry run python -m unittest discover -s tests -v
```

## 数据格式

记录保存在 `data/records.json`，文件内容是一个 JSON 数组：

```json
[
  {
    "id": 1,
    "type": "expense",
    "amount": 35.5,
    "category": "餐饮",
    "note": "午饭",
    "date": "2026-08-03",
    "source": "manual",
    "external_id": ""
  }
]
```

字段说明：

- `id`：自动生成的整数 ID
- `type`：`income` 或 `expense`
- `amount`：大于 0 的金额
- `category`：记录分类
- `note`：备注
- `date`：`YYYY-MM-DD` 格式的日期
- `source`：记录来源，手动添加时为 `manual`
- `external_id`：外部平台交易 ID，手动添加的记录为空
