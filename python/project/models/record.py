from dataclasses import dataclass, field
from datetime import datetime


@dataclass
class Record:
    type: str
    amount: float
    category: str
    id: int
    date: str = field(default_factory=lambda: datetime.now().strftime("%Y-%m-%d"))
    note: str = ""
    source: str = "manual"
    external_id: str = ""

    def __str__(self) -> str:
        type_name = {
            "income": "收入",
            "expense": "支出",
        }.get(self.type, "未知")

        return (
            f"{self.id:<4} "
            f"{type_name:<4} "
            f"{self.amount:<10.2f} "
            f"{self.category:<8} "
            f"{self.date:<12} "
            f"{self.source:<10} "
            f"{self.note}"
        )

    def to_dict(self) -> dict:
        return {
            "id": self.id,
            "type": self.type,
            "amount": self.amount,
            "note": self.note,
            "category": self.category,
            "date": self.date,
            "source": self.source,
            "external_id": self.external_id,
        }

    @classmethod
    def from_dict(cls, data: dict) -> "Record":
        record_id = int(data["id"])
        record_type = str(data["type"])
        amount = float(data["amount"])
        category = str(data["category"]).strip()
        date = str(data.get("date", datetime.now().strftime("%Y-%m-%d")))

        if record_id <= 0:
            raise ValueError("ID 必须大于 0")
        if record_type not in ["income", "expense"]:
            raise ValueError("类型必须是 income 或 expense")
        if amount <= 0:
            raise ValueError("金额必须大于 0")
        if not category:
            raise ValueError("分类不能为空")

        try:
            datetime.strptime(date, "%Y-%m-%d")
        except ValueError as error:
            raise ValueError("日期格式必须是 YYYY-MM-DD") from error

        return cls(
            id=record_id,
            type=record_type,
            amount=amount,
            category=category,
            note=str(data.get("note", "")),
            date=date,
            source=str(data.get("source", "manual")),
            external_id=str(data.get("external_id", "")),
        )
