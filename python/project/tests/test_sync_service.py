import unittest
from unittest.mock import AsyncMock, patch

from services import sync_service


class SyncServiceTests(unittest.IsolatedAsyncioTestCase):
    async def test_sync_adds_records_once(self) -> None:
        record_list = []

        with (
            patch.object(sync_service.asyncio, "sleep", new=AsyncMock()),
            patch.object(sync_service, "save_data", return_value=(True, "")),
        ):
            await sync_service.sync_external_records(record_list)
            await sync_service.sync_external_records(record_list)

        self.assertEqual(len(record_list), 6)
        self.assertEqual(
            [record.id for record in record_list],
            [1, 2, 3, 4, 5, 6],
        )
        self.assertEqual(len({record.external_id for record in record_list}), 6)

    async def test_sync_does_not_change_memory_when_save_fails(self) -> None:
        record_list = []

        with (
            patch.object(sync_service.asyncio, "sleep", new=AsyncMock()),
            patch.object(sync_service, "save_data", return_value=(False, "error")),
        ):
            await sync_service.sync_external_records(record_list)

        self.assertEqual(record_list, [])


if __name__ == "__main__":
    unittest.main()
