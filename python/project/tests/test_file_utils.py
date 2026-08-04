import json
import tempfile
import unittest
from pathlib import Path

from models.record import Record
from utils.file_utils import load_data, save_data


class FileUtilsTests(unittest.TestCase):
    def test_save_and_load_records(self) -> None:
        with tempfile.TemporaryDirectory() as directory:
            file_path = Path(directory) / "records.json"
            record = Record(
                id=1,
                type="expense",
                amount=12.5,
                category="交通",
                date="2026-08-03",
            )

            saved, error = save_data([record.to_dict()], file_path)
            loaded = load_data(file_path)

        self.assertTrue(saved, error)
        self.assertEqual(loaded, [record])

    def test_load_skips_invalid_records(self) -> None:
        with tempfile.TemporaryDirectory() as directory:
            file_path = Path(directory) / "records.json"
            file_path.write_text(
                json.dumps(
                    [
                        {
                            "id": 1,
                            "type": "expense",
                            "amount": -1,
                            "category": "餐饮",
                        }
                    ]
                ),
                encoding="utf-8",
            )

            loaded = load_data(file_path)

        self.assertEqual(loaded, [])


if __name__ == "__main__":
    unittest.main()
