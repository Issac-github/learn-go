from models.record import Record
from utils.file_utils import save_data


def add_record(record_list: list[Record], data: Record) -> list[Record] | None:
    record_list.append(data)
    data_list = [record.to_dict() for record in record_list]
    saved, _ = save_data(data_list)
    if saved is not True:
        print("保存失败")
        record_list.pop()
        return
    return record_list


def show_record_list(
    record_list: list[Record],
    title: str = "全部记录",
    sort_by: str = "id",
) -> None:
    print(f"====== {title} ======")

    if not record_list:
        print("暂无记录")
        return

    if sort_by == "id":
        sorted_record_list = sorted(record_list, key=lambda item: item.id)
    elif sort_by == "date":
        sorted_record_list = sorted(
            record_list,
            key=lambda record: (record.date, record.id),
        )
    else:
        sorted_record_list = record_list

    print(
        f"{'ID':<4} "
        f"{'类型':<4} "
        f"{'金额':<10} "
        f"{'分类':<8} "
        f"{'日期':<12} "
        f"{'来源':<10} "
        f"{'备注'}"
    )
    for record in sorted_record_list:
        print(record)


def search_record(
    record_list: list[Record],
    search_field: str,
    search_value: str,
) -> list[Record]:
    result_list = []

    for record in record_list:
        if search_field == "type" and record.type == search_value:
            result_list.append(record)
        elif search_field == "category" and record.category == search_value:
            result_list.append(record)
        elif search_field == "date" and record.date == search_value:
            result_list.append(record)
        elif search_field == "source" and record.source == search_value:
            result_list.append(record)

    return result_list


def analyze_record(record_list: list[Record]) -> dict:
    total_income = sum(
        record.amount for record in record_list if record.type == "income"
    )
    total_expense = sum(
        record.amount for record in record_list if record.type == "expense"
    )
    max_expense = max(
        (
            record.amount
            for record in record_list
            if record.type == "expense"
        ),
        default=0,
    )

    category_total = {}
    for record in record_list:
        if record.type == "expense":
            category_total[record.category] = (
                category_total.get(record.category, 0) + record.amount
            )

    if category_total:
        top_expense_category = max(category_total, key=category_total.get)
    else:
        top_expense_category = "无"

    return {
        "total_expense": total_expense,
        "total_income": total_income,
        "total_amount": total_income - total_expense,
        "count": len(record_list),
        "max_expense": max_expense,
        "category_total": category_total,
        "top_expense_category": top_expense_category,
    }


def delete_record(record_list: list[Record], record_id: int) -> bool:
    found = False
    found_item: Record | None = None
    original_index: int | None = None
    for index, item in enumerate(record_list):
        if item.id == record_id:
            print(item)
            confirmation = input("确认删除吗？输入 y 删除：").strip().lower()
            if confirmation != "y":
                print("已取消删除")
                return False
            record_list.remove(item)
            found = True
            found_item = item
            original_index = index
            break
    if found and found_item is not None and original_index is not None:
        new_list = [record.to_dict() for record in record_list]
        saved, _ = save_data(new_list)
        if saved is not True:
            record_list.insert(original_index, found_item)
            print("保存失败")
            return False
        return True
    else:
        print("没有找到对应记录")
        return False
