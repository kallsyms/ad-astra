import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from analyze_collection_trial import incident, jsonl


class IncidentTests(unittest.TestCase):
    # Hardware Restoration frame 2637; validates the shared envelope only.
    # It is NOT a collection fixture or evidence of collectible semantics.
    def test_hardware_incident(self):
        data = bytes.fromhex('0dbb01a47f1fbce8800000003bcd7b2000')
        decoded = incident(data)
        self.assertEqual(decoded['events'], [2934])
        self.assertEqual(decoded['arguments'], [])
        self.assertEqual(len(bytes.fromhex(decoded['payload_hex'])), 13)

    def test_live_multi_event_collectible(self):
        data = bytes.fromhex(
            '12f037889470b89d0c8800000003bcd7b212804000811c9dc5811c9dc5811c9dc52'
            '00000000ef35ec80c0003c4dda8b71ca135d50defc3fa1b7b7242edf8383d963ad8'
            '83d0c1c8260bee30000000e0')
        decoded = incident(data)
        self.assertEqual(decoded['events'], [1504, 1777])
        self.assertEqual(decoded['arguments'], [])
        self.assertEqual(len(bytes.fromhex(decoded['payload_hex'])), 74)
        for length in range(len(data)):
            with self.subTest(length=length), self.assertRaises(ValueError):
                incident(data[:length])

    def test_live_jsonl_partial_tail_only(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory)/'events.jsonl'
            path.write_text('{"step": 0}\n{"step":')
            self.assertEqual(jsonl(path), [{'step': 0}])
            path.write_text('{"step": 0}\n{"step":\n')
            with self.assertRaises(ValueError):
                jsonl(path)
            path.write_text('{"step":\n{"step": 1}')
            with self.assertRaises(ValueError):
                jsonl(path)

    def test_reject_truncation_and_nonzero_padding(self):
        data = bytes.fromhex('0dbb01a47f1fbce8800000003bcd7b2000')
        with self.assertRaises(ValueError):
            incident(data[:-1])
        with self.assertRaises(ValueError):
            incident(data[:-1]+b'\x01')
        with self.assertRaises(ValueError):
            incident(data+b'\0')

    def test_reject_excess_count(self):
        with self.assertRaises(ValueError):
            incident(b'\xf8\0\0')


if __name__ == '__main__':
    unittest.main()
