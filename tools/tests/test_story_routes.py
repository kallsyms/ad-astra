import copy
import json
from pathlib import Path
import sys
import unittest
from unittest.mock import Mock, patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from analyze_story_sensors import frames, sensor_records, first_sense_record
from analyze_story_waypoints import waypoint_delta
from rpcs3_mission_route import live_context, validate_route
from rpcs3_visual_drive import validate

ROOT = Path(__file__).resolve().parents[2]


class StoryRouteTests(unittest.TestCase):
    def test_restoration_marker_and_ghost_reference(self):
        path = ROOT/'captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl'
        marker = ghost = None
        for conn, row in frames(path):
            p = bytes.fromhex(row['payload_hex'])
            if conn == 2 and row['frame_order'] == 2286 and row['id'] == 9 and p[9:13] == bytes.fromhex('00000005'):
                for record in sensor_records(p[17:], include_payload=True)['records']:
                    if record['variant'] == 32:
                        marker = waypoint_delta(record)
                        bad = dict(record, bits=record['bits']+1)
                        with self.assertRaises(ValueError):
                            waypoint_delta(bad)
            if conn == 3 and row['frame_order'] == 2637 and row['id'] == 8 and p[9:13] == bytes.fromhex('00000006'):
                ghost = first_sense_record(p[21:])
        self.assertEqual(marker['state'], 3)
        self.assertAlmostEqual(marker['points'][0]['position'][0], -83.9132538)
        self.assertAlmostEqual(marker['points'][0]['position'][1], -651.8060913)
        self.assertEqual(len(marker['points']), 10)
        self.assertEqual((ghost['key'], ghost['variant'], ghost['index']), ('d7f68da0', 4, 52))
        self.assertEqual(ghost['payload_start_bit'], 66)

    def test_capture_scene_framing_and_truncation(self):
        path = ROOT/'captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl'
        seen = {}
        for _, row in frames(path):
            if row['frame_order'] in (917, 1110, 1410):
                data = bytes.fromhex(row['payload_hex'])[17:]
                parsed = sensor_records(data)
                seen[row['frame_order']] = len(parsed['records'])
                with self.assertRaises(ValueError):
                    sensor_records(data[:-1])
        self.assertEqual(seen, {917: 120, 1110: 115, 1410: 120})

    def test_replay_rejects_missing_evidence_and_unbounded_input(self):
        route = json.loads((ROOT/'tools/input_examples/routes/tower_retrieve_ship.json').read_text())
        self.assertEqual(len(validate_route(route)), 3)
        bad = copy.deepcopy(route)
        del bad['hops'][0]['verify_bubble_only']
        with self.assertRaises(ValueError):
            validate_route(bad)
        bad = copy.deepcopy(route)
        bad['hops'][0]['actions'][0]['seconds'] = 600
        with self.assertRaises(ValueError):
            validate_route(bad)
        bad = copy.deepcopy(route)
        bad['hops'][1]['id'] = bad['hops'][0]['id']
        with self.assertRaises(ValueError):
            validate_route(bad)

    def test_authored_ghost_hold_keeps_visual_limits(self):
        route = json.loads((ROOT/'tools/input_examples/routes/restoration_ghost_transition.json').read_text())
        self.assertEqual(len(validate_route(route)), 4)
        action = route['hops'][-1]['actions'][0]
        with self.assertRaises(ValueError):
            validate(dict(status='continue', actions=[action]))
        route['hops'][-1]['actions'][0]['seconds'] = 9
        with self.assertRaises(ValueError):
            validate_route(route)

    def test_wrong_activity_stops_before_any_emulator_control(self):
        remote = Mock()
        with patch('rpcs3_mission_route.latest_selection', return_value=('0801', 1)):
            with self.assertRaisesRegex(RuntimeError, 'wrong mission'):
                live_context(remote, Path('unused'), '0802')
        remote.ctl.assert_not_called()


if __name__ == '__main__':
    unittest.main()
