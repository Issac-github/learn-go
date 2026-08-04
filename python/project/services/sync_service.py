import asyncio
import time
from datetime import datetime

from models.record import Record
from utils.file_utils import save_data


async def fetch_bank_records() -> list[dict]:
    print("正在同步银行账单……")
    await asyncio.sleep(1)

    return [
        {
            "type": "expense",
            "amount": 25,
            "category": "餐饮",
            "note": "银行卡消费",
            "source": "bank",
            "external_id": "bank-001",
        },
        {
            "type": "income",
            "amount": 5000,
            "category": "工资",
            "note": "工资到账",
            "source": "bank",
            "external_id": "bank-002",
        },
    ]


async def fetch_wechat_records() -> list[dict]:
    print("正在同步微信账单……")
    await asyncio.sleep(2)

    return [
        {
            "type": "expense",
            "amount": 18,
            "category": "交通",
            "note": "微信乘车",
            "source": "wechat",
            "external_id": "wechat-001",
        },
        {
            "type": "expense",
            "amount": 35,
            "category": "餐饮",
            "note": "微信支付午饭",
            "source": "wechat",
            "external_id": "wechat-002",
        },
    ]


async def fetch_alipay_records() -> list[dict]:
    print("正在同步支付宝账单……")
    await asyncio.sleep(3)

    return [
        {
            "type": "expense",
            "amount": 50,
            "category": "购物",
            "note": "支付宝购物",
            "source": "alipay",
            "external_id": "alipay-001",
        },
        {
            "type": "expense",
            "amount": 12,
            "category": "交通",
            "note": "支付宝公交",
            "source": "alipay",
            "external_id": "alipay-002",
        },
    ]


async def fetch_with_timeout(source_name: str, coroutine) -> list[dict]:
    try:
        return await asyncio.wait_for(coroutine, 4)
    except asyncio.TimeoutError:
        print(f"{source_name}账单同步超时")
        return []


async def sync_external_records(record_list: list[Record]) -> None:
    start_time = time.perf_counter()

    bank_task = asyncio.create_task(
        fetch_with_timeout("银行", fetch_bank_records())
    )
    wechat_task = asyncio.create_task(
        fetch_with_timeout("微信", fetch_wechat_records())
    )
    alipay_task = asyncio.create_task(
        fetch_with_timeout("支付宝", fetch_alipay_records())
    )

    results = await asyncio.gather(
        bank_task,
        wechat_task,
        alipay_task,
    )

    external_data_list = []

    for result in results:
        external_data_list.extend(result)

    next_id = max([record.id for record in record_list], default=0) + 1

    today = datetime.now().strftime("%Y-%m-%d")
    new_record_list = []
    existing_external_ids = {
        record.external_id
        for record in record_list
        if record.external_id
    }

    for data in external_data_list:
        external_id = str(data.get("external_id", ""))
        if external_id and external_id in existing_external_ids:
            continue

        record = Record(
            id=next_id,
            type=data["type"],
            amount=float(data["amount"]),
            category=data["category"],
            note=data.get("note", ""),
            date=data.get("date", today),
            source=data.get("source", "external"),
            external_id=external_id,
        )

        new_record_list.append(record)
        if external_id:
            existing_external_ids.add(external_id)
        next_id += 1

    if not new_record_list:
        elapsed_time = time.perf_counter() - start_time
        print("\n没有新的外部账单")
        print(f"总耗时：{elapsed_time:.2f} 秒")
        return

    all_record_list = record_list + new_record_list
    data_list = [record.to_dict() for record in all_record_list]
    saved, _ = save_data(data_list)

    if not saved:
        print("同步记录保存失败")
        return

    record_list.extend(new_record_list)

    elapsed_time = time.perf_counter() - start_time
    print(f"\n同步完成，共获取 {len(new_record_list)} 条记录")
    print(f"总耗时：{elapsed_time:.2f} 秒")
