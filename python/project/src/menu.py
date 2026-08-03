from datetime import datetime
from src.model import Record
from src.service import (
    add_record,
    analyze_record,
    delete_record,
    load_record_list,
    search_record,
    show_record_list,
)


def show_menu(record_list: list):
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
        print(type(user_input))

        choice = None

        try:
            choice = int(user_input)
        except ValueError:
            print("输入无效")

        if choice == 1:
            date = input("请输入日期（留空使用今天）：").strip()
            if not date:
                date = datetime.now().strftime("%Y-%m-%d")
            while True:
                note = input("请输入备注: ")
                try:
                    amount = float(input("请输入金额: "))
                    if amount > 0:
                        break
                except ValueError as e:
                    print(str(e))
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
            show_record_list(record_list)
        elif choice == 3:
            txt = input("请输入查询内容: ").strip()
            result_list = search_record(record_list=record_list, txt=txt)
            print(result_list)
        elif choice == 4:
            print(analyze_record(record_list))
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
            load_record_list()
        elif choice == 0:
            return
        else:
            print("输入选项暂时未支持")
