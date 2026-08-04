import asyncio

from datetime import datetime

from models.record import Record
from services.record_service import (
    add_record,
    analyze_record,
    delete_record,
    search_record,
    show_record_list,
)
from services.sync_service import sync_external_records
from utils.file_utils import load_data


def show_menu(record_list: list[Record]):
    print("====== Python 记账本 ======\n")

    options = {
        "1": "添加记录",
        "2": "查看全部记录",
        "3": "查询记录",
        "4": "查看统计",
        "5": "删除记录",
        "6": "异步同步外部账单",
        "0": "退出",
    }
    for key, value in options.items():
        print(f"{key}: {value}")

    while True:
        user_input = input("请输入选项: ")
        print(f"输入选项：{user_input}")

        choice = None

        try:
            choice = int(user_input)
        except ValueError:
            print("输入无效")
            continue

        if choice == 1:
            while True:
                date = input("请输入日期（留空使用今天）：").strip()
                if not date:
                    date = datetime.now().strftime("%Y-%m-%d")
                    break
                try:
                    datetime.strptime(date, "%Y-%m-%d")
                    break
                except ValueError:
                    print("日期格式错误，请输入 YYYY-MM-DD")
            while True:
                note = input("请输入备注: ")
                try:
                    amount = float(input("请输入金额: "))
                    if amount > 0:
                        break
                    else:
                        print("金额必须大于0")
                except ValueError as e:
                    print("金额格式错误")
            while True:
                category = input("请输入分类: ")
                if category.strip() != "":
                    break
                else:
                    print("分类不能为空")
            while True:
                _type = input("请输入类型: ")
                if _type in ["income", "expense"]:
                    break
                else:
                    print("类型必须是income或expense")
            add_record(
                record_list,
                Record(
                    amount=amount,
                    type=_type,
                    category=category,
                    note=note,
                    id=max(
                        [record.id for record in record_list],
                        default=0,
                    )
                    + 1,
                    date=date,
                ),
            )
        elif choice == 2:
            print("1. 按 ID 排序")
            print("2. 按日期排序")

            sort_choice = input("请选择排序方式：").strip()

            if sort_choice == "1":
                show_record_list(
                    record_list,
                    title="全部记录",
                    sort_by="id",
                )
            elif sort_choice == "2":
                show_record_list(
                    record_list,
                    title="全部记录",
                    sort_by="date",
                )
            else:
                print("排序选项不合法")
        elif choice == 3:
            print("1. 按收入或支出查询")
            print("2. 按分类查询")
            print("3. 按日期查询")
            print("4. 按来源查询")

            search_choice = input("请选择查询方式：").strip()

            if search_choice == "1":
                search_field = "type"
                search_value = input("请输入类型（income/expense）：").strip()
                if search_value not in ["income", "expense"]:
                    print("类型必须是 income 或 expense")
                    continue
            elif search_choice == "2":
                search_field = "category"
                search_value = input("请输入分类：").strip()
            elif search_choice == "3":
                search_field = "date"
                search_value = input("请输入日期（YYYY-MM-DD）：").strip()
                try:
                    datetime.strptime(search_value, "%Y-%m-%d")
                except ValueError:
                    print("日期格式错误，请输入 YYYY-MM-DD")
                    continue
            elif search_choice == "4":
                search_field = "source"
                search_value = input("请输入来源：").strip()
            else:
                print("查询选项不合法")
                continue

            if not search_value:
                print("查询内容不能为空")
                continue

            result_list = search_record(
                record_list=record_list,
                search_field=search_field,
                search_value=search_value,
            )
            show_record_list(result_list, title="查询结果")
        elif choice == 4:
            summary = analyze_record(record_list)

            print("====== 统计结果 ======")
            print(f"总收入：{summary['total_income']:.2f}")
            print(f"总支出：{summary['total_expense']:.2f}")
            print(f"当前结余：{summary['total_amount']:.2f}")
            print(f"记录数量：{summary['count']}")
            print(f"最大一笔支出：{summary['max_expense']:.2f}")
            print(f"支出最多分类：{summary['top_expense_category']}")

            if summary["category_total"]:
                print("分类支出：")
                for category, amount in summary["category_total"].items():
                    print(f"  {category}：{amount:.2f}")
        elif choice == 5:
            show_record_list(record_list)
            while True:
                try:
                    record_id = int(input("请输入id: "))
                    delete_record(record_list, record_id)
                    break
                except ValueError as e:
                    print("参数类型错误")
        elif choice == 6:
            asyncio.run(
                sync_external_records(record_list)
            )
        elif choice == 0:
            return
        else:
            print("输入选项暂时未支持")


def main() -> None:
    record_list = load_data()
    show_menu(record_list)


if __name__ == "__main__":
    main()
