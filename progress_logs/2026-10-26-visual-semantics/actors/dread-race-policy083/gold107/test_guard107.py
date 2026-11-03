import copy
import json
from pathlib import Path
import unittest
from unittest.mock import patch
import subprocess

import gold_guard107

from gold_guard107 import validate
from ctl_gold107 import check_command


class GoldApproachGuards(unittest.TestCase):
    def setUp(self):
        self.actual = json.loads(Path(__file__).with_name('actual-fixture107.json').read_text())['sample']
        self.fixed = validate(self.actual)

    def refuses(self, change):
        changed = copy.deepcopy(self.actual)
        change(changed)
        with self.assertRaises(RuntimeError):
            validate(changed, self.fixed)

    def test_stage_imports(self):
        import run_gold107
        self.assertEqual(run_gold107.ROOT, '/home/nickgregory/d1-visual-semantics-20261026/actors/dread-race-policy083')
        from rpcs3_assist_probe import process_identity
        from rpcs3_mission_route import latest_selection, live_context
        from rpcs3ctl import PineClient
        from rpcs3_inactivity_probe import inspect
        self.assertTrue(all(callable(x) for x in (process_identity, latest_selection, live_context, PineClient, inspect)))

    def test_actual_captured_body_and_source_are_accepted(self):
        self.assertEqual(validate(self.actual, self.fixed), self.fixed)

    def test_full_body_generation_change_refuses(self):
        self.refuses(lambda s: s['actor']['physics'].update(owner=s['actor']['physics']['owner'] ^ 0x10000))

    def test_process_start_change_refuses(self):
        self.refuses(lambda s: s['process'].__setitem__(1, s['process'][1] + 1))

    def test_admission_and_selection_changes_refuse(self):
        self.refuses(lambda s: s.update(admission_sha256='0' * 64))
        self.refuses(lambda s: s.update(selector='0' * 24))

    def test_current_and_camera_changes_refuse(self):
        self.refuses(lambda s: s.update(current=160))
        self.refuses(lambda s: s['actor']['camera'].update(camera_mode=0))

    def test_target20_or_foreign_owner_refuses(self):
        self.refuses(lambda s: s['mission'].update(script_hash='829cc48fcbbe0264c4a5e4731cd0f18fdc30286a51c480453b114ae956f1d237'))
        self.refuses(lambda s: s['mission'].update(owner='foreign'))

    def test_armed_race_or_earned_state_change_refuses(self):
        self.refuses(lambda s: s['mission']['state'].update(raceArmed=True))
        self.refuses(lambda s: s['mission']['state'].update(beacons=[True, True, True]))

    def test_bounded_position_and_scene_epoch_refuse(self):
        self.refuses(lambda s: s['actor'].update(position=[500, 50, 10]))
        self.refuses(lambda s: s['mission']['state'].update(sceneEpoch=s['mission']['state']['sceneEpoch'] + 1))

    def test_ordinary_bounded_controls_and_neutral_release(self):
        self.assertTrue(check_command(['pad', 'stick', 'left', '--x', '0', '--y', '-1', '--duration', '1']))
        self.assertTrue(check_command(['pad', 'press', 'l3', '--duration', '0.12']))
        self.assertTrue(check_command(['pad', 'set', '--buttons', 'cross', '--ttl-ms', '1500', '--l2', '0', '--r2', '0']))
        self.assertFalse(check_command(['pad', 'clear', '--all']))
        self.assertFalse(check_command(['pad', 'caps']))

    def test_interaction_attack_and_unbounded_controls_refuse(self):
        for args in [
            ['pad', 'press', 'square', '--duration', '1'],
            ['pad', 'press', 'r1', '--duration', '1'],
            ['pad', 'press', 'l1', '--duration', '1'],
            ['pad', 'stick', 'left', '--duration', '5'],
            ['pad', 'set', '--buttons', 'cross', '--ttl-ms', '5000'],
            ['memory', 'teleport', '--x', '300'],
        ]:
            with self.subTest(args=args), self.assertRaises(RuntimeError):
                check_command(args)


class ReadOnlySettlingControls(unittest.TestCase):
    def test_transient_read_error_preserves_diagnostics_then_qualifies(self):
        actual = json.loads(Path(__file__).with_name('actual-fixture107.json').read_text())['sample']
        gold_guard107.validate(actual)
        error = subprocess.CalledProcessError(1, ['memory', 'actor'], output='partial actual words', stderr='physics read refused')
        diagnostics = []
        with patch.object(gold_guard107, '_sample', side_effect=[error, actual]) as reader:
            result = gold_guard107.sample(1, None, None, diagnostic=lambda *a, **k: diagnostics.append((a, k)),
                                          clock=lambda: 0, sleep=lambda _: None)
        self.assertIs(result, actual)
        self.assertEqual(reader.call_count, 2)
        self.assertEqual(diagnostics[0][1]['stderr'], 'physics read refused')
        self.assertEqual(diagnostics[0][1]['stdout'], 'partial actual words')

    def test_semantic_identity_refusal_is_not_retried(self):
        with patch.object(gold_guard107, '_sample', side_effect=RuntimeError('full owner changed')) as reader:
            with self.assertRaisesRegex(RuntimeError, 'full owner changed'):
                gold_guard107.sample(1, None, None)
        self.assertEqual(reader.call_count, 1)

    def test_repeated_read_error_expires_without_qualified_result(self):
        error = subprocess.CalledProcessError(1, ['memory', 'actor'], stderr='refusal')
        diagnostics = []
        with patch.object(gold_guard107, '_sample', side_effect=error) as reader:
            with self.assertRaises(subprocess.CalledProcessError):
                gold_guard107.sample(1, None, None, diagnostic=lambda *a, **k: diagnostics.append((a, k)),
                                      clock=iter([0, 0, 3]).__next__, sleep=lambda _: None)
        self.assertEqual(reader.call_count, 2)
        self.assertEqual(len(diagnostics), 2)

    def test_timeout_is_not_retried(self):
        with patch.object(gold_guard107, '_sample', side_effect=subprocess.TimeoutExpired(['memory', 'actor'], 20)) as reader:
            with self.assertRaises(subprocess.TimeoutExpired):
                gold_guard107.sample(1, None, None)
        self.assertEqual(reader.call_count, 1)


if __name__ == '__main__':
    unittest.main()
