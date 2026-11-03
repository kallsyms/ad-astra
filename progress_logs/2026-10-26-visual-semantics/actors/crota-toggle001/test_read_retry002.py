import unittest
from unittest.mock import Mock, patch
from read_crota_toggle002 import fresh_complete_sample


class ReadRetryCases(unittest.TestCase):
    def test_mixed_read_is_discarded_before_a_new_complete_sample(self):
        row = {"owner": 123, "unit": 456, "shield": 0}
        read = Mock(side_effect=[RuntimeError("target moved during observation"), row])
        guard, record = Mock(), Mock()
        self.assertEqual(fresh_complete_sample(read, guard, record, float("inf")), row)
        self.assertEqual(read.call_count, 2)
        guard.assert_called_once()
        record.assert_called_once()

    def test_foreign_source_stops_without_second_read(self):
        read = Mock(side_effect=RuntimeError("target moved during observation"))
        guard = Mock(side_effect=RuntimeError("pinned owner changed"))
        record = Mock()
        with self.assertRaisesRegex(RuntimeError, "pinned owner changed"):
            fresh_complete_sample(read, guard, record, float("inf"))
        self.assertEqual(read.call_count, 1)
        record.assert_not_called()

    def test_second_mixed_read_is_final_refusal(self):
        read = Mock(side_effect=RuntimeError("target moved during observation"))
        with self.assertRaisesRegex(RuntimeError, "target moved"):
            fresh_complete_sample(read, Mock(), Mock(), float("inf"))
        self.assertEqual(read.call_count, 2)

    def test_expired_bound_or_other_guard_never_retries(self):
        for error, deadline in [("target moved during observation", 0), ("controller changed", float("inf"))]:
            with self.subTest(error=error):
                read = Mock(side_effect=RuntimeError(error))
                with self.assertRaisesRegex(RuntimeError, error):
                    fresh_complete_sample(read, Mock(), Mock(), deadline)
                self.assertEqual(read.call_count, 1)


if __name__ == "__main__":
    unittest.main()
