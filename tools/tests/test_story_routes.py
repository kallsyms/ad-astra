import copy
import json
from pathlib import Path
import sys
import unittest
from unittest.mock import Mock, patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from analyze_story_sensors import frames, sensor_records, first_sense_record
from analyze_story_waypoints import waypoint_delta
from rpcs3_mission_route import live_context, validate_route, observed_trigger_signals
from rpcs3_visual_drive import validate
from rpcs3_visual_drive import primary_activity_connection

ROOT = Path(__file__).resolve().parents[2]


class StoryRouteTests(unittest.TestCase):
    def test_sensor_payload_hash_distinguishes_nonbyte_aligned_representation(self):
        # Hand-framed S05: epoch 0x12, no owner update, sequence 0x01020304,
        # one 4c63792c:1:24 record, five payload bits 10110, then list end.
        # Those bits are b0 when MSB-aligned and 16 when right-aligned.
        body = bytes.fromhex('1200810182298c6f2580a006000000016c')
        legacy = sensor_records(body)['records'][0]
        record = sensor_records(body, include_payload=True)['records'][0]
        self.assertEqual((record['key'], record['variant'], record['index'], record['bits']),
                         ('4c63792c', 1, 24, 5))
        self.assertEqual(record['payload_hex'], 'b0')
        self.assertEqual(record['payload_sha256'],
                         'f4f97c88c409dcf3789b5b518da3f7d266c488066e97a606e38a150779880735')
        self.assertEqual(record['sha256'],
                         '7cb7c4547cf2653590d7a9ace60cc623d25148adfbc88a89aeb0ef88da7839ba')
        self.assertEqual(legacy, {key: value for key, value in record.items()
                                  if key not in ('payload_hex', 'payload_sha256')})

    def test_sensor_payload_hash_agrees_for_byte_aligned_record(self):
        # Same independently framed header, with eight payload bits 10110110.
        body = bytes.fromhex('1200810182298c6f2580a006000000022d80')
        record = sensor_records(body, include_payload=True)['records'][0]
        self.assertEqual(record['bits'], 8)
        self.assertEqual(record['payload_hex'], 'b6')
        self.assertEqual(record['sha256'], record['payload_sha256'])
        self.assertEqual(record['payload_sha256'],
                         'ca41841c5c98e34f4a3ae83d9220940395301a9616f69d6672b04ea322f28eb0')

    def test_devils_routes_and_view_policy(self):
        for name in ('devils_lair_approach', 'devils_lair_refinery_combat'):
            route = json.loads((ROOT/'tools/input_examples/routes'/f'{name}.json').read_text())
            validate_route(route)
            route['hops'][0]['prealign_view'] = 'yes'
            with self.assertRaisesRegex(ValueError, 'prealign_view'):
                validate_route(route)
            route['hops'][0].update(prealign_view=True, preserve_view=True)
            with self.assertRaisesRegex(ValueError, 'conflicts'):
                validate_route(route)

    def test_trigger_guard_is_scoped_to_current_launch_and_connection(self):
        fixture = json.loads((ROOT/'captures/ps3/analysis/20260912-mission-reconciliation/trigger47.json').read_text())
        conn, row = fixture['connection'], fixture['frame']
        with patch('rpcs3_mission_route.frames', return_value=[(conn, row)]):
            self.assertEqual(observed_trigger_signals(Path('unused'), conn, row['frame_ts']), {'41d61614:29:47'})
            self.assertEqual(observed_trigger_signals(Path('unused'), conn+1, 0), set())
            self.assertEqual(observed_trigger_signals(Path('unused'), conn, row['frame_ts']+.001), set())

    def test_trigger_envelope_opaque_word_does_not_change_the_native_body(self):
        fixture = json.loads((ROOT/'captures/ps3/analysis/20260912-mission-reconciliation/trigger47.json').read_text())
        conn = fixture['connection']
        for header in (0, 1, 2):
            with self.subTest(header=header):
                row = copy.deepcopy(fixture['frame'])
                payload = bytearray.fromhex(row['payload_hex'])
                payload[17:21] = header.to_bytes(4, 'big')
                row['payload_hex'] = payload.hex()
                with patch('rpcs3_mission_route.frames', return_value=[(conn, row)]):
                    self.assertEqual(observed_trigger_signals(Path('unused'), conn, 0),
                                     {'41d61614:29:47'})
                    self.assertEqual(observed_trigger_signals(Path('unused'), conn+1, 0), set())
                    self.assertEqual(observed_trigger_signals(Path('unused'), conn, row['frame_ts']+.001), set())
                payload[16] ^= 1
                row['payload_hex'] = payload.hex()
                with patch('rpcs3_mission_route.frames', return_value=[(conn, row)]):
                    self.assertEqual(observed_trigger_signals(Path('unused'), conn, 0), set())

    def test_primary_binding_survives_world_retirement_but_not_primary_failure(self):
        sessions = {
            1: dict(events=[dict(time=101, client=False, kind=5)],
                    transitions=[dict(time=102, index=48)], last_client=120),
            2: dict(events=[dict(time=103, client=False, kind=5),
                            dict(time=121, client=True, kind=14)],
                    transitions=[dict(time=104, index=48)], last_client=121),
            3: dict(events=[dict(time=110, client=False, kind=5)],
                    transitions=[dict(time=111, index=48)], last_client=122),
        }
        self.assertEqual(primary_activity_connection(sessions, 100), 1)
        remote = Mock()
        remote.ctl.side_effect = [Mock(stdout='{"status":"running"}'), Mock(stdout='{"uuid":"test"}')]
        with patch('rpcs3_mission_route.latest_selection', return_value=('0801', 100)), \
             patch('rpcs3_mission_route.read_activity_sessions', return_value=sessions), \
             patch('rpcs3_mission_route.time.time', return_value=123):
            self.assertEqual(live_context(remote, Path('unused'), '0801')[:2], (1, 48))
        sessions[1]['last_client'] = 100
        remote.ctl.side_effect = [Mock(stdout='{"status":"running"}')]
        with patch('rpcs3_mission_route.latest_selection', return_value=('0801', 100)), \
             patch('rpcs3_mission_route.read_activity_sessions', return_value=sessions), \
             patch('rpcs3_mission_route.time.time', return_value=123):
            with self.assertRaisesRegex(RuntimeError, 'traffic stalled'):
                live_context(remote, Path('unused'), '0801')

    def test_reconnected_primary_requires_same_admitted_service(self):
        def session(token, admitted, last):
            return dict(admission_token=token, admitted_at=admitted,
                        events=[dict(time=admitted, client=False, kind=5)],
                        transitions=[dict(time=admitted+1, index=16)], last_client=last)
        sessions = {1: session('primary', 101, 120),
                    2: session('world-host', 105, 140),
                    3: session('primary', 125, 140)}
        self.assertEqual(primary_activity_connection(sessions, 100), 3)
        sessions[1]['last_client'] = 130
        self.assertEqual(primary_activity_connection(sessions, 100), 1)
        sessions[1]['last_client'] = 120
        sessions[1]['events'].append(dict(time=120, client=True, kind=14))
        self.assertEqual(primary_activity_connection(sessions, 100), 1)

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

class IntroAuthorityPrefixTests(unittest.TestCase):
    def test_combined_goal_delta_keeps_current_reference(self):
        from verify_bubble_roundtrip import authority
        payload = bytes.fromhex('b1c7abb08cd6000001c1480102393b8afffffffea1cc021c7abb08cd600000f600')
        with self.assertRaises(ValueError):
            authority(payload)
        result = authority(payload, allow_unparsed_tail=True)
        self.assertEqual(result['current']['index'], 112)
        self.assertEqual(result['state'], 5)
        self.assertGreater(result['unparsed_tail_bit'], 0)


if __name__ == '__main__':
    unittest.main()
