import importlib.util
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch


SPEC = importlib.util.spec_from_file_location('load_gate', Path(__file__).parents[1] / 'rpcs3_load_gate.py')
gate = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(gate)


class LoadGateTests(unittest.TestCase):
    def run_gate(self, playable_at, change=None, traffic_age=0):
        now = [0.0]
        records = []

        def observe():
            result = dict(process=[97, 123], process_after=[97, 123],
                          identity={'id': 'NPUB31202', 'game-version': '01.24', 'uuid': gate.UUID},
                          ordinal=32, camera={'player_index': 0, 'camera_mode': 4 if now[0] >= playable_at else 2})
            if change and now[0] >= 8:
                change(result)
            return result

        def sleep(seconds):
            now[0] += seconds

        result = gate.wait_for_playable(observe,
            lambda: dict(frame_order=int(now[0] * 10), age_seconds=traffic_age),
            (97, 123), 32, records, clock=lambda: now[0], sleep=sleep)
        return result, records

    def test_current_can_precede_playable_camera_by_75_seconds(self):
        result, records = self.run_gate(75)
        self.assertEqual(result['elapsed_seconds'], 75)
        self.assertGreater(len(records), 10)

    def test_loading_does_not_reset_or_exceed_total_budget(self):
        with self.assertRaisesRegex(RuntimeError, 'within120s'):
            self.run_gate(121)

    def test_pid_reuse_is_fatal_while_loading(self):
        with self.assertRaisesRegex(RuntimeError, 'process identity changed'):
            self.run_gate(75, lambda row: row.update(process_after=[97, 124]))

    def test_executable_change_is_fatal_while_loading(self):
        with self.assertRaisesRegex(RuntimeError, 'executable identity changed'):
            self.run_gate(75, lambda row: row['identity'].update(uuid='other'))

    def test_playable_camera_does_not_admit_stale_traffic(self):
        with self.assertRaisesRegex(RuntimeError, 'within120s'):
            self.run_gate(1, traffic_age=20)

    def test_changed_local_player_slot_is_fatal(self):
        with self.assertRaisesRegex(RuntimeError, 'another local player slot'):
            self.run_gate(75, lambda row: row['camera'].update(player_index=1))

    def test_real_cli_preserves_process_refusal_without_admission(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            environment, output = root / 'environment.json', root / 'result.json'
            environment.write_text('{}')
            observed = dict(process=[97, 124], process_after=[97, 124],
                identity={'id': 'NPUB31202', 'game-version': '01.24', 'uuid': gate.UUID},
                ordinal=32, camera={'player_index': 0, 'camera_mode': 4})
            argv = ['rpcs3_load_gate.py', '--client', 'owned-client', '--environment', str(environment),
                    '--pid', '97', '--start', '123', '--ordinal', '32', '--client-ip', '172.30.185.20', '--trace', str(root / 'trace'),
                    '--output', str(output)]
            process = subprocess.CompletedProcess([], 0, json.dumps(observed), '')
            with patch.object(sys, 'argv', argv), patch.object(gate.subprocess, 'run', return_value=process):
                with self.assertRaisesRegex(RuntimeError, 'process identity changed'):
                    gate.main()
            receipt = json.loads(output.read_text())
            self.assertEqual(receipt['status'], 'refused')
            self.assertEqual(receipt['records'][0]['observation']['process'], [97, 124])
            self.assertEqual(receipt['command'][-2:], [gate.OBSERVE, '97'])

    def test_another_clients_newer_frames_do_not_supply_own_freshness(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            for index, client in enumerate(('172.30.185.20:38676', '172.30.198.20:41416')):
                (root / f'connection-{index:03}.bap.jsonl').write_text(json.dumps({'client': client}) + '\n')
            own = dict(kind='bap_frame', conn_index=0, frame_order=334,
                       frame_ts=100, direction='client_to_server')
            other = dict(kind='bap_frame', conn_index=1, frame_order=999,
                         frame_ts=125, direction='client_to_server')
            trace = root / 'decrypted_bap.jsonl'
            trace.write_text(json.dumps(own) + '\n' + json.dumps(other) + '\n')
            with patch.object(gate.time, 'time', return_value=125):
                result = gate.ordinary_traffic(trace, '172.30.185.20')
            self.assertEqual(result['frame_order'], 334)
            self.assertEqual(result['age_seconds'], 25)
            self.assertIsNone(gate.ordinary_traffic(trace, '172.30.199.20')['frame_order'])

    def test_guest_program_compiles_without_executing_pine(self):
        compile(gate.OBSERVE, '<exact load gate guest observation>', 'exec')


if __name__ == '__main__':
    unittest.main()
