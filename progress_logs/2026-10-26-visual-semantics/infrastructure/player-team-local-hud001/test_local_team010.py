"""Caller controls use retained P17 bytes; mutations below are disclosed models."""

import copy
import hashlib
import json
from pathlib import Path
import tempfile
import unittest
import sys
from unittest.mock import patch

import run_local_team010 as caller


HERE = Path(__file__).resolve().parent


def original():
    path = HERE / 'retained-p17/native-A001.json'
    data = path.read_bytes()
    assert hashlib.sha256(data).hexdigest() == '3ff9bc9fe1c7b2a20c9bef65e1ed2f0faca5dbffe94d9133bbba5dc6c0e77c73'
    row = json.loads(data)
    # Added fixed reader keys model the new guard's output shape, not a new
    # native capture. All existing F12/F15/F16 and HUD bytes are original P17 A.
    row['local_player_binding'] = {'full_player_handle': 0x01002000,
                                  'getter_Team_address': row['player_metadata']['resolved_source'] + 9}
    row['local_source_sha256'] = 'reader-source-model'
    return row


def treatment(before):
    row = copy.deepcopy(before)
    row['actual_local_metadata_Team'] = 17
    data = bytearray.fromhex(row['F12_native_hex'])
    data[0x45] = 17
    row['F12_native_hex'] = data.hex()
    hud = bytearray.fromhex(row['hud_bonus_model_hex'])
    hud[12:16] = bytes.fromhex('f03ab45a')
    hud[16:20] = (3).to_bytes(4, 'big')
    row['hud_bonus_model_hex'] = hud.hex()
    row['hud_bonus_rows'][0].update(message_key='f03ab45a', perspective=3)
    board = bytearray.fromhex(row['F15_native_hex'])
    tick = before['native_ticks_after'] + 1
    board[8 + 0x4460:8 + 0x4464] = tick.to_bytes(4, 'big', signed=True)
    row['F15_native_hex'] = board.hex()
    row['F15_native_sha256'] = hashlib.sha256(board).hexdigest()
    row['native_ticks_before'] = row['native_ticks_after'] = tick
    row['started_unix'] += 1
    row['finished_unix'] += 1
    return row


def receipt_context():
    return {'session_id': 'activity-offline-Team010', 'catalog': 'pvp_anomaly',
            'activity': 'offline-model', 'selection': {}, 'generation': 1,
            'occurrence': 1, 'epoch': 0, 'current': {'Index': 0},
            'character_key': caller.CHARACTER, 'committed_record_bits': 1,
            'committed_record_hex': '80'}


class CallerControls(unittest.TestCase):
    def test_only_expected_input_clock_and_HUD_changes_pass(self):
        before = original()
        after = treatment(before)
        caller.compare_snapshots(before, after, 17)

    def test_each_non_target_native_or_binding_delta_refuses(self):
        before = original()
        for name in ('F12 companion', 'F15 entry Team', 'metadata', 'full handle',
                     'F16 companion', 'HUD argument', 'unknown output field'):
            with self.subTest(name=name):
                row = treatment(before)
                if name == 'F12 companion':
                    data = bytearray.fromhex(row['F12_native_hex'])
                    data[0x44] ^= 1
                    row['F12_native_hex'] = data.hex()
                elif name == 'F15 entry Team':
                    data = bytearray.fromhex(row['F15_native_hex'])
                    data[8 + 0x4448] = 17
                    row['F15_native_hex'] = data.hex()
                    row['F15_native_sha256'] = hashlib.sha256(data).hexdigest()
                elif name == 'metadata':
                    row['player_metadata']['nested_offset'] += 4
                elif name == 'full handle':
                    row['local_player_binding']['full_player_handle'] += 1
                elif name == 'F16 companion':
                    data = bytearray.fromhex(row['F16_native_hex'])
                    data[0x10] ^= 1
                    row['F16_native_hex'] = data.hex()
                    row['F16_native_sha256'] = hashlib.sha256(data).hexdigest()
                elif name == 'HUD argument':
                    data = bytearray.fromhex(row['hud_bonus_model_hex'])
                    data[8] ^= 1
                    row['hud_bonus_model_hex'] = data.hex()
                else:
                    row['unreviewed_native_value'] = 1
                with self.assertRaises(RuntimeError):
                    caller.compare_snapshots(before, row, 17)

    def test_hash_pair_and_clock_regression_refuse(self):
        before = original()
        row = treatment(before)
        row['F15_native_sha256'] = 'wrong'
        with self.assertRaises(RuntimeError):
            caller.compare_snapshots(before, row, 17)
        row = treatment(before)
        row['native_ticks_before'] = before['native_ticks_after'] - 1
        with self.assertRaises(RuntimeError):
            caller.compare_snapshots(before, row, 17)

    def trial(self, directory):
        trial = object.__new__(caller.TeamTrial)
        trial.root = Path(directory)
        trial.evidence = trial.root / 'evidence'
        trial.probe = trial.root / 'probe'
        (trial.probe / 'requests').mkdir(parents=True)
        trial.session = 'activity-offline-Team010'
        trial.uncertain = False
        return trial

    def test_actual_atomic_request_pairs_complete_Go_zero_echo(self):
        with tempfile.TemporaryDirectory() as directory:
            trial = self.trial(directory)
            replace = Path.replace

            def delivered(path, target):
                result = replace(path, target)
                request = json.loads(target.read_text())
                blob = target.read_bytes()
                echo = {'value': None, 'setup_state': None, 'parameters': None, **request}
                record = {'case_id': request['case_id'], 'status': 'written',
                          'request_sha256': hashlib.sha256(blob).hexdigest(),
                          'source_digest': caller.SOURCE, 'binary_sha256': caller.BINARY,
                          'request': echo, 'result': receipt_context()}
                (trial.probe / 'receipts-local-team001.jsonl').write_text(json.dumps(record) + '\n')
                return result

            with patch.object(Path, 'replace', delivered):
                result = trial.request('B', 'publish', value=17)
            self.assertEqual(result['session_id'], trial.session)
            request = json.loads((trial.probe / 'request-local-team001.json').read_text())
            self.assertNotIn('parameters', request)
            self.assertNotIn('setup_state', request)
            self.assertEqual(request['value'], 17)
            with self.assertRaises(RuntimeError):
                trial.request('B', 'publish', value=17)

    def test_missing_terminal_records_uncertainty_and_blocks_A2(self):
        with tempfile.TemporaryDirectory() as directory:
            trial = self.trial(directory)
            with patch.object(caller.time, 'monotonic', side_effect=[0, 20]):
                with self.assertRaises(TimeoutError):
                    trial.request('B', 'publish', value=17)
            self.assertTrue((trial.probe / 'uncertain010.json').exists())
            with self.assertRaises(RuntimeError):
                trial.request('A2', 'restore')
            self.assertFalse((trial.probe / 'requests/LTEAM001-A2.json').exists())

    def test_wrong_request_source_or_echo_refuses(self):
        request = {'action': 'publish', 'value': 17}
        record = {'request_sha256': 'digest', 'source_digest': caller.SOURCE,
                  'binary_sha256': caller.BINARY, 'request': {
                      'value': 17, 'setup_state': None, 'parameters': None, **request},
                  'status': 'written', 'result': receipt_context()}
        caller.final_receipt(record, request, 'digest')
        for key, value in [('request_sha256', 'other'), ('source_digest', 'other'),
                           ('status', 'publication_error_state_may_be_uncertain'),
                           ('request', {'action': 'publish', 'value': 17})]:
            with self.subTest(key=key):
                changed = {**record, key: value}
                with self.assertRaises(RuntimeError):
                    caller.final_receipt(changed, request, 'digest')

    def test_actual_CLI_closes_after_failed_or_completed_compare(self):
        for fail in (False, True):
            with self.subTest(fail=fail):
                events = []

                class Trial:
                    def compare(self):
                        events.append('compare')
                        if fail:
                            raise RuntimeError('modeled uncertain delivery')

                    def record(self, *args, **kwargs):
                        events.append('record')

                    def teardown(self):
                        events.append('teardown')

                with patch.object(caller, 'TeamTrial', Trial), patch.object(sys, 'argv', ['caller', 'compare']):
                    if fail:
                        with self.assertRaises(RuntimeError):
                            caller.main()
                    else:
                        caller.main()
                self.assertEqual(events[-1], 'teardown')

    def test_bootstrap_pad_clear_failure_closes_owned_trial(self):
        events = []

        class Trial:
            def bootstrap(self):
                events.append('bootstrap')

            def run(self, *args):
                raise RuntimeError('modeled pad clear failure')

            def record(self, *args, **kwargs):
                events.append('record')

            def teardown(self):
                events.append('teardown')

        with patch.object(caller, 'TeamTrial', Trial), patch.object(sys, 'argv', ['caller', 'bootstrap']):
            with self.assertRaisesRegex(RuntimeError, 'pad clear failure'):
                caller.main()
        self.assertEqual(events, ['bootstrap', 'record', 'teardown'])

    def test_predecessor_refusal_happens_before_the_B_request(self):
        with tempfile.TemporaryDirectory() as directory:
            trial = self.trial(directory)
            initial = receipt_context()
            (trial.probe / 'initial-context010.json').write_text(json.dumps(initial))
            events = []
            baseline = {'Team': 16, 'CharacterKey': int(caller.CHARACTER, 16)}
            clock = original()['native_ticks_after']

            def request(case, action, board=False, **extra):
                events.append(('request', case))
                result = receipt_context()
                if case == 'board-capture':
                    result['baseline'] = {'Unknown4438': []}
                elif case == 'player-capture':
                    result['baseline'] = baseline
                else:
                    result['committed'] = baseline
                return result

            def native(label, team, message=False):
                nonlocal clock
                events.append(('native', label))
                row = original()
                clock += 1
                row['native_ticks_before'] = row['native_ticks_after'] = clock
                if label == 'B-predecessor':
                    row['player_metadata']['nested_offset'] += 4
                return row

            trial.request, trial.native = request, native
            trial.screenshot = lambda label: events.append(('screenshot', label))
            with self.assertRaises(RuntimeError):
                trial.compare()
            self.assertIn(('native', 'B-predecessor'), events)
            self.assertNotIn(('request', 'B'), events)
            self.assertNotIn(('request', 'A2'), events)


if __name__ == '__main__':
    unittest.main()
