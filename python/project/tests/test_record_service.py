import unittest
from unittest.mock import patch

from models.record import Record
from services import record_service


def make_record(record_id: int, category: str = "餐饮") -> Record:
    return Record(
        id=record_id,
        type="expense",
        amount=10,
        category=category,
        date="2026-08-03",
    )


class RecordServiceTests(unittest.TestCase):
    def test_add_record_rolls_back_when_save_fails(self) -> None:
        record_list = [make_record(1)]

        with patch.object(record_service, "save_data", return_value=(False, "error")):
            result = record_service.add_record(record_list, make_record(2))

        self.assertIsNone(result)
        self.assertEqual([record.id for record in record_list], [1])

    def test_delete_record_restores_original_position_when_save_fails(self) -> None:
        record_list = [make_record(1), make_record(2), make_record(3)]

        with (
            patch("builtins.input", return_value="y"),
            patch.object(record_service, "save_data", return_value=(False, "error")),
        ):
            result = record_service.delete_record(record_list, 2)

        self.assertFalse(result)
        self.assertEqual([record.id for record in record_list], [1, 2, 3])

    def test_search_and_analyze_records(self) -> None:
        record_list = [
            make_record(1),
            Record(
                id=2,
                type="income",
                amount=100,
                category="工资",
                date="2026-08-03",
            ),
        ]

        result = record_service.search_record(record_list, "type", "expense")
        summary = record_service.analyze_record(record_list)

        self.assertEqual([record.id for record in result], [1])
        self.assertEqual(summary["total_income"], 100)
        self.assertEqual(summary["total_expense"], 10)
        self.assertEqual(summary["total_amount"], 90)


if __name__ == "__main__":
    unittest.main()
