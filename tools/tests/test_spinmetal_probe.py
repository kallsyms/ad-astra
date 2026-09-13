"""Check the small capture-backed Spinmetal state probe codec."""
import json
from pathlib import Path
import sys
import unittest
sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from patrol_sensor_probe import encode_records, set_spinmetal_state
from analyze_story_sensors import sensor_records
ROOT = Path(__file__).resolve().parents[2]

class SpinmetalProbeTests(unittest.TestCase):
    def setUp(self):
        fixture = json.loads((ROOT/'captures/ps3/analysis/20260911-spinmetal/activation-records.json').read_text())
        self.record = fixture['updates'][0]['records'][0]
        lifecycle = json.loads((ROOT/'captures/ps3/analysis/20260911-spinmetal/activation-lifecycle.json').read_text())
        self.hardware_transitions = [r for o in lifecycle['observations'] if o['direction'] == 'server' for r in o['records']]

    def test_capture_identity_and_two_live_toggles(self):
        self.assertEqual(set_spinmetal_state(self.record, 1, True), self.record)
        for counter, enabled, prefix in [(2, False, 'e000000090'), (3, True, 'e0000000f0')]:
            with self.subTest(counter=counter, enabled=enabled):
                changed = set_spinmetal_state(self.record, counter, enabled)
                self.assertTrue(changed['payload_hex'].startswith(prefix))
                self.assertEqual(changed['payload_hex'], self.hardware_transitions[counter-2]['payload_hex'])
                decoded = sensor_records(encode_records([changed]), True)['records']
                self.assertEqual(decoded, [changed])
        self.assertEqual(self.record['payload_hex'], 'e0000000702393b8a01fffc0')

    def test_reject_other_layouts_and_out_of_range(self):
        for changes in [{'key':'00b02852'}, {'variant':3}, {'index':7}, {'bits':259}, {'payload_hex':'00'}]:
            with self.subTest(changes=changes), self.assertRaises(ValueError):
                set_spinmetal_state(dict(self.record, **changes), 2, False)
        for counter in [0, -1, 0x7fffffff]:
            with self.subTest(counter=counter), self.assertRaises(ValueError):
                set_spinmetal_state(self.record, counter, False)

if __name__ == '__main__':
    unittest.main()
