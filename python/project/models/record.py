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

    def to_dict(self):
        return {
            "id": self.id,
            "type": self.type,
            "amount": self.amount,
            "note": self.note,
            "category": self.category,
            "date": self.date,
            "source": self.source
        }

    @classmethod
    def from_dict(cls, data: dict) -> "Record":
        return cls(
            id=int(data["id"]),
            type=str(data["type"]),
            amount=float(data["amount"]),
            category=str(data["category"]),
            note=str(data.get("note", "")),
            date=str(
                data.get(
                    "date",
                    datetime.now().strftime("%Y-%m-%d"),
                )
            ),
            source=str(data.get("source", "manual")),
        )
