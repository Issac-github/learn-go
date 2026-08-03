from src.model import Record
from src.storage import save_data


def add_record(record_list: list, data: Record) -> list[Record]:
    record_list.append(data)
    data_list = [record.to_dict() for record in record_list]
    saved, _ = save_data(data_list)
    if saved is not True:
        print("保存失败")
        return
    return record_list


def show_record_list(record_list: list):
    print(record_list)


def search_record(record_list: list, txt: str) -> list[Record]:
    if txt == "":
        return record_list
    result_list = []
    for item in record_list:
        if txt in item.type or txt in item.category or txt in item.note:
            result_list.append(item)
    return result_list


def analyze_record(record_list: list):
    total_expense = 0
    total_income = 0
    total_amount = 0
    max_expense = 0
    max_income = 0
    for item in record_list:
        if item.type == "expense":
            total_expense += item.amount
            total_amount -= item.amount
            max_expense = max(max_expense, item.amount)
        if item.type == "income":
            total_income += item.amount
            total_amount += item.amount
            max_income = max(max_income, item.amount)
    return {
        "total_expense": total_expense,
        "total_income": total_income,
        "total_amount": total_amount,
        "count": len(record_list),
        "max_expense": max_expense,
        "max_income": max_income

    }


def delete_record(record_list: list, record_id: int):
    found = False
    for item in record_list:
        if item.id == record_id:
            print(item)
            confirmation = input("确认删除吗？输入 y 删除：").strip().lower()
            if confirmation != "y":
                print("已取消删除")
                return False
            record_list.remove(item)
            found = True
            break
    if found:
        new_list = [record.to_dict() for record in record_list]
        saved, _ = save_data(new_list)
        if saved is not True:
            print("保存失败")
    else:
        print("没有找到对应记录")
        return False

def load_record_list():
    return
