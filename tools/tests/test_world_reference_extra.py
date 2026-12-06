"""Decode optional reference scalars from independent native loading reports."""

import json
from pathlib import Path
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from verify_bubble_roundtrip import authority

ROOT = Path(__file__).resolve().parents[2]


class WorldReferenceExtraTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        fixture = ROOT / 'progress_logs/ps4-port/roi-raid-foundry-native-nest-load.json'
        cls.reports = {
            row['frame']: bytes.fromhex(row['body_hex'])
            for row in json.loads(fixture.read_text())['records']
            if row['kind'] == 0x15
        }

    def test_native_scalar_continuations_keep_requested_identity(self):
        for frame, expected_extra in ((853, 1), (861, 0)):
            with self.subTest(frame=frame):
                report = authority(self.reports[frame], allow_unparsed_tail=True)
                self.assertEqual(report['requested'], {
                    'ordinal': 192, 'hash': 0x7892b07e, 'index': 192,
                    'kind': 0, 'mode': 0, 'extra': expected_extra,
                })
        self.assertEqual(authority(self.reports[853], allow_unparsed_tail=True)['current']['index'], -1)

    def test_absent_scalar_and_later_current_are_independent(self):
        initial = authority(self.reports[839], allow_unparsed_tail=True)
        self.assertNotIn('extra', initial['requested'])
        later = authority(self.reports[868], allow_unparsed_tail=True)
        self.assertEqual(later['current']['index'], 192)
        self.assertEqual(later['current']['hash'], 0x7892b07e)
        self.assertEqual(later['requested']['index'], -1)

    def test_truncated_optional_scalar_does_not_supply_current(self):
        with self.assertRaisesRegex(ValueError, 'truncated schema'):
            authority(self.reports[861][:-3], allow_unparsed_tail=True)


if __name__ == '__main__':
    unittest.main()
