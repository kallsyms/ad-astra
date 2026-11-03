"""Exact CLI/native freshness and whole-receipt controls; no live I/O."""
import copy
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import time
import types
import unittest
from unittest.mock import patch

import observe118
import sequence118
import states118
import window118


def native(state='actor'):
    entity = 0x50000001
    value = dict(context={'selected': 1}, actor={'entity': entity, 'generation': 7},
                 actor_source={'triplet': [1, 0, 0]}, filter_source={'triplet': [3, 0, 0]},
                 holder_source={'triplet': [5, 0, 0]}, holder_words=[0, 0, 0x51D22AA9, 0x2100003D, 0xFFFFFFFF],
                 indexed_head=dict(root=1, group={'handle': 0x80006000}, ordinal=0,
                                   count=64, base=0, cell=9, head=0x90000001),
                 recipients=[{'target_entity': entity}] if state == 'actor' else [],
                 target_member=state == 'actor',
                 filter_reference=[0x51D22AA9, 0x02000025] if state == 'actor' else [0x811C9DC5, 0xFF00FFFF])
    return dict(qualified=True, phase=state, time=100, process=[123, 456], native=value,
                observations=[{'guardian': 0x70000001, 'current': [32, 0x811C9DC5, 32]}] * 2)


class HostControls(unittest.TestCase):
    def config(self, output, probe):
        return dict(native=dict(pid=123, start_ticks=456, guardian=0x70000001,
                                character='2000000021f35ec8', current_index=32,
                                current_hash=0x811C9DC5), native_dir=str(output), probe_dir=str(probe))

    def test_exact_real_cli_argument_preflight(self):
        config = dict(native=dict(pid=123, start_ticks=456, guardian=0x70000001,
                                  character='2000000021f35ec8', current_index=32,
                                  current_hash=0x811C9DC5))
        with tempfile.TemporaryDirectory() as temporary:
            path = Path(temporary) / 'binding.json'
            output = Path(temporary) / 'original.json'
            path.write_text(json.dumps(config))
            result = subprocess.run([sys.executable, str(Path(observe118.__file__)),
                                     '--config', str(path), '--phase', 'actor',
                                     '--output', str(output), '--print-argv'],
                                    check=True, capture_output=True, text=True)
            command = json.loads(result.stdout)
            self.assertEqual(command[command.index('--character') + 1], '0x2000000021f35ec8')
            self.assertEqual(command[command.index('--guardian') + 1], '0x70000001')
            self.assertFalse(output.exists(), 'CPU preflight must not run the observer')

    def test_fresh_original_native_and_exact_membership(self):
        for state in ('actor', 'null'):
            sequence118.check_native(native(state), state, 101, now=102)

    def test_stale_original_and_fresh_rewrite_of_old_body_refuse(self):
        for stamp, now in ((101, 104), (120, 121)):
            with self.subTest(stamp=stamp), self.assertRaisesRegex(RuntimeError, 'stale'):
                sequence118.check_native(native(), 'actor', stamp, now=now)

    def test_null_cache_with_old_recipient_is_unsettled(self):
        sample = native('null')
        sample['native']['recipients'] = [{'target_entity': 0x50000001}]
        sample['native']['target_member'] = True
        with self.assertRaisesRegex(RuntimeError, 'not reached'):
            sequence118.check_native(sample, 'null', 101, now=102)

    def test_foreign_or_duplicate_recipient_does_not_qualify(self):
        for targets in ([0x50000002], [0x50000001, 0x50000001]):
            sample = native()
            sample['native']['recipients'] = [{'target_entity': entity} for entity in targets]
            with self.subTest(targets=targets), self.assertRaisesRegex(RuntimeError, 'not reached'):
                sequence118.check_native(sample, 'actor', 101, now=102)

    def test_output_changes_do_not_hide_actor_generation_changes(self):
        first = native()
        second = native('null')
        self.assertEqual(sequence118.held_native(first), sequence118.held_native(second))
        second['native']['actor']['generation'] += 1
        self.assertNotEqual(sequence118.held_native(first), sequence118.held_native(second))

    def test_sequence_and_uncertain_publication_cleanup(self):
        for fail in (False, True):
            with self.subTest(fail=fail):
                fixture = SequenceFixture(fail)
                if fail:
                    with self.assertRaisesRegex(RuntimeError, 'uncertain publication'):
                        sequence118.execute(fixture.request, fixture.observe, fixture.retain, fixture.cleanup)
                    self.assertEqual(fixture.actions, ['capture-original', 'A-same-actor', 'B-null'])
                    self.assertTrue(fixture.final['publication_uncertain'])
                    self.assertFalse(fixture.final['restored'])
                else:
                    sequence118.execute(fixture.request, fixture.observe, fixture.retain, fixture.cleanup)
                    self.assertEqual(fixture.actions, ['capture-original', 'A-same-actor', 'B-null',
                                                       'A2-actor', 'cleanup-authored-original'])
                    self.assertTrue(fixture.final['restored'])

    def test_real_window_missing_output_retains_independent_refusal(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            config = root / 'config.json'
            output = root / 'missing'
            config.write_text(json.dumps(self.config(output, root / 'probe')))
            self.assertEqual(window118.main(['--config', str(config), '--output-dir', str(output)]), 1)
            summary = json.loads((root / 'missing-summary.json').read_text())
            self.assertIn('precreated empty owned output', summary['refusal'])
            self.assertFalse(output.exists())
            self.assertEqual(summary['requests'], [])

    def test_real_window_original_aliases_and_full_success(self):
        fixture = SequenceFixture(False)
        def send(label, config):
            if label == 'inspect':
                return {}
            table = {'capture-original': ('capture', '', None),
                     'A-same-actor': ('publish', '/Predicates/0/Actor', states118.ACTOR),
                     'B-null': ('publish', '/Predicates/0/Actor', states118.NULL),
                     'A2-actor': ('publish', '/Predicates/0/Actor', states118.ACTOR),
                     'cleanup-authored-original': ('restore', '', None)}
            return fixture.request(label, *table[label])
        def read(arguments):
            state = arguments[arguments.index('--phase') + 1]
            if state != fixture.state:
                raise RuntimeError('fake caller state differs')
            result = native(state)
            result['time'] = time.time() - 0.01
            path = Path(arguments[arguments.index('--output') + 1])
            with path.open('x') as stream:
                json.dump(result, stream)
            return 0
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            output, probe = root / 'originals', root / 'probe'
            output.mkdir()
            probe.mkdir()
            config = root / 'config.json'
            config.write_text(json.dumps(self.config(output, probe)))
            with patch.dict(sys.modules, {'read_recipient117': types.SimpleNamespace(main=read),
                                          'request118': types.SimpleNamespace(send=send)}):
                self.assertEqual(window118.main(['--config', str(config), '--output-dir', str(output)]), 0)
            alias = output / 'B-null-applied.json'
            original = output / 'B-null-applied-attempt0.json'
            self.assertEqual(alias.stat().st_ino, original.stat().st_ino)
            self.assertEqual(alias.stat().st_mtime_ns, original.stat().st_mtime_ns)
            summary = json.loads((root / 'originals-summary.json').read_text())
            self.assertTrue(summary['cleanup']['restored'])


class SequenceFixture:
    def __init__(self, fail):
        self.fail, self.state = fail, 'actor'
        self.actions = []
        self.baseline = dict(filter=states118.state('actor'), retained={'full': 1}, effective={'full': 1},
                             actor={'Enabled': True}, holder={'Filter': 'fixed'}, lifetime={'PhaseIndex': 4})

    def request(self, label, action, field='', value=None):
        self.actions.append(label)
        if action == 'capture':
            return dict(baseline=self.baseline)
        if self.fail and label == 'B-null':
            raise RuntimeError('uncertain publication')
        desired = 'null' if value == states118.NULL else 'actor'
        before = dict(copy.deepcopy(self.baseline), filter=states118.state(self.state))
        self.state = desired
        return dict(captured_original=self.baseline, before=before,
                    requested_filter=states118.state(desired), committed=states118.state(desired))

    def observe(self, label, state):
        if state != self.state:
            raise RuntimeError('fixture state differs')
        result = native(state)
        result['time'] = time.time() - 0.01
        return result, time.time()

    def retain(self, label, report):
        pass

    def cleanup(self, report):
        self.final = report


if __name__ == '__main__':
    unittest.main()
