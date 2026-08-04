import unittest

from models.record import Record


class RecordTests(unittest.TestCase):
    def test_to_dict_and_from_dict_round_trip(self) -> None:
        original = Record(
            id=1,
            type="expense",
            amount=35.5,
            category="餐饮",
            date="2026-08-03",
            note="午饭",
            source="wechat",
            external_id="wechat-001",
        )

        restored = Record.from_dict(original.to_dict())

        self.assertEqual(restored, original)

    def test_from_dict_rejects_invalid_business_data(self) -> None:
        invalid_values = [
            {"type": "other", "amount": 10, "category": "餐饮"},
            {"type": "expense", "amount": 0, "category": "餐饮"},
            {"type": "expense", "amount": 10, "category": ""},
            {
                "type": "expense",
                "amount": 10,
                "category": "餐饮",
                "date": "2026-02-30",
            },
        ]

        for values in invalid_values:
            with self.subTest(values=values):
                with self.assertRaises(ValueError):
                    Record.from_dict({"id": 1, **values})


if __name__ == "__main__":
    unittest.main()
