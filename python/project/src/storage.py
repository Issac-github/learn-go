import json
from pathlib import Path
from typing import Optional

from src.model import Record

DEFAULT_FILE_PATH = Path(__file__).resolve().parent / "data.json"


def load_data(file_path: str | Path | None = None) -> list[Record]:
    file_path = file_path or DEFAULT_FILE_PATH
    file = Path(Path(file_path))
    # file = Path(file_path) if file_path else DEFAULT_FILE_PATH

    if file.is_file():
        try:
            with open(file, "r", encoding="utf-8") as f:
                raw_json = json.load(f)
        except FileNotFoundError:
            print("数据文件不存在，将使用空记录")
            return []
        except json.JSONDecodeError as e:
            print(f"JSON 文件格式错误：第 {e.lineno} 行，第 {e.colno} 列")
            return []
        if not isinstance(raw_json, list):
            return []

        record_list = []
        for index, item in enumerate(raw_json):
            if not isinstance(item, dict):
                print(f"第 {index} 条数据不是对象，已经跳过")
                continue
            try:
                record = Record.from_dict(item)
            except KeyError as e:
                print(f"第 {index} 条记录缺少字段：{e}")
                continue
            except (TypeError, ValueError) as e:
                print(f"第 {index} 条记录字段类型错误：{e}")
                continue
            record_list.append(record)
        return record_list

    else:
        default_data = []
        file.parent.mkdir(parents=True, exist_ok=True)
        with open(file, "w", encoding="utf-8") as f:
            json.dump(default_data, f, ensure_ascii=False, indent=2)
        return default_data


def save_data(data: list, file_path: str = DEFAULT_FILE_PATH) -> tuple[bool, str]:
    try:
        with open(file_path, "w", encoding="utf-8") as f:
            json.dump(data, f, ensure_ascii=False, indent=2)
        return True, ""
    except TypeError as e:
        print(f"数据类型错误: {e}")
        return False, str(e)
    except IOError as e:
        print(f"写入文件错误: {e}")
        return False, str(e)
    except Exception as e:
        print(f"未知错误: {e}")
        return False, str(e)
