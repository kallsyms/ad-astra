import json
from pathlib import Path
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from rpcs3_record_guardian_intro import fired_ammo, recording_route


class GuardianRecordingTests(unittest.TestCase):
    def test_automatic_rifle_bursts_require_visible_ammo_decrease(self):
        self.assertEqual(fired_ammo(24, '23\n'), 23)
        self.assertEqual(fired_ammo(23, '21\n'), 21)
        for text in ('23', '24', '19', '', '21 293', '2I'):
            with self.assertRaises(ValueError):
                fired_ammo(23, text)

    def test_all_route_inputs_retained_with_destination_pauses(self):
        path = Path(__file__).resolve().parents[1]/'input_examples/routes/guardian_first_weapon.json'
        source = json.loads(path.read_text())
        original = json.dumps(source)
        result = recording_route(source)
        self.assertEqual(len(result['hops']), 24)
        for before, after in zip(source['hops'], result['hops']):
            self.assertEqual(after['actions'][1:], before['actions'])
            self.assertEqual(after['actions'][0]['kind'], 'wait')
            self.assertGreaterEqual(after['actions'][0]['seconds'], 3)
            self.assertGreaterEqual(after['dwell_seconds'], max(3, before['dwell_seconds']))
            for key in ('id', 'position', 'angles', 'from_bubble', 'to_bubble', 'expect_text'):
                self.assertEqual(after.get(key), before.get(key))
        self.assertEqual(json.dumps(source), original)
        for invalid in (0, 2.9, 31):
            with self.assertRaises(ValueError):
                recording_route(source, invalid)


if __name__ == '__main__':
    unittest.main()
