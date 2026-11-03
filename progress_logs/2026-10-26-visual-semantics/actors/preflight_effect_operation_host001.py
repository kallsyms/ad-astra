#!/usr/bin/env python3
"""Actual-writer JSON replay and expected component-list variation fixtures."""
import copy
import hashlib
import json
from pathlib import Path
import sys
import unittest
from unittest.mock import patch

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parents[2] / 'tools'))
import run_crota_effect_operation as host
import read_crota_effect_operation as native_reader
from preflight_player_effect_identifiers import Fixture as EffectFixture
from preflight_effect_identifier_context import Fixture as ContextFixture

API = json.loads((HERE / 'effect-operation-actual-api-json001.json').read_text())['rows']
BASE = API[0]['result']['captured_original']
IDENTITY = {name: API[0]['result'][name] for name in host.IDENTITY}


def capture():
    return dict(copy.deepcopy(IDENTITY), baseline=copy.deepcopy(BASE))


class Replay:
    def __init__(self, fail=None):
        self.fail = fail
        self.calls, self.qualifications, self.cleanup = [], [], None
        self.current = None

    def request(self, label, action, operation=None):
        self.calls.append((label, action, operation))
        if action == 'capture':
            return capture()
        if label == self.fail:
            raise RuntimeError('fixture uncertain transport after request submission')
        index = {'setup-fixed-Include-e400': 0, 'A-Include-control': 1,
                 'B-Exclude': 2, 'C-Include-restored': 3,
                 'cleanup-authored-original': 4}[label]
        result = copy.deepcopy(API[index]['result'])
        if action == 'restore' and self.current == 1:
            # Exact actual B-state snapshot emitted as the next leg's Before;
            # original cleanup payload/result shape is also actual writer data.
            result['before'] = copy.deepcopy(API[3]['result']['before'])
        self.current = (result['committed']['Predicates'][2]['Operation']
                        if len(result['committed']['Predicates']) == 3 else None)
        return result

    def guard(self, operation, measured):
        if self.current != operation:
            raise RuntimeError('fixture current/native expected-state mismatch')

    def qualify(self, operation, freeze):
        self.qualifications.append((operation, freeze))
        self.guard(operation, False)

    def measure(self, label, operation, measured):
        self.guard(operation, measured)
        if self.fail == 'measure-B' and label == 'B-Exclude':
            raise RuntimeError('fixture image failure after known B write')

    def run(self):
        def cleanup(value):
            self.cleanup = value
        return host.execute(IDENTITY['session_id'], self.request, self.guard, self.measure,
                            lambda label, operation, measured: self.guard(operation, measured),
                            self.qualify, cleanup)


def native_fixture():
    path = Path('/tmp/effect-identifier-holder-native-fixture.json')
    raw = path.read_bytes()
    assert hashlib.sha256(raw).hexdigest() == 'd999bb595db0f4d39edf71f1b2a64d54da3d4ae16da7ddb573722fd3ec080302'
    result = json.loads(raw)
    result['after']['filter']['non_inside_cache_words'] = list(result['after']['filter']['cache_words'])
    result['after']['filter']['non_inside_cache_words'][0] = 2
    result['after']['filter']['non_inside_cache_words'][28:40] = [0] * 12
    eligible = EffectFixture().run()
    eligible['context_after']['independent_darkness_sources'] = ContextFixture().run()['independent_darkness_sources']
    result['eligible'] = eligible
    result['effect_registration'] = dict(selector=0x80800623, code=0x00581308, toc=0x01891798)
    return result


class HostTests(unittest.TestCase):
    def test_actual_retained_cache_prefix_with_fixed_ID_and_operation(self):
        original = native_fixture()['after']['filter']
        entry = original['entry']
        resource, sensor = entry['resource_address'], entry['sensor_address']
        class CacheClient:
            def __init__(self):
                self.data = {}
                for address, count in ((resource, 256), (sensor, 64)):
                    self.put(address, [0] * count)
                self.put(resource, original['header'])
                self.put(resource + 0x104, [7])
                self.put(sensor, [0xF72ADF7F, 0x2100005E, 0xFFFFFFFF, 0x80800750])
                self.put(resource + 0x110, original['cache_words'])
            def put(self, address, values):
                for index, value in enumerate(values):
                    self.data[address + index * 4] = value
            def read(self, op, address):
                word = self.data[address & ~3]
                if op == 'read8':
                    return word >> (24 - 8 * (address & 3)) & 255
                if op == 'read16':
                    return word >> (16 - 8 * (address & 3)) & 65535
                return word
            def read_many(self, requests):
                return [self.read(op, address) for op, address in requests]
        client = CacheClient()
        with patch.object(native_reader.volume, 'resource', return_value=original['sensor_link']):
            base = native_reader.read_filter(client, entry)
            self.assertEqual(base['predicates']['count'], 2)
            client.put(resource + 0x110, [3])
            client.put(resource + 0x180, [0x80800623])
            client.put(resource + 0x190, [0, 0xE40065E2])
            control = native_reader.read_filter(client, entry)
            client.put(resource + 0x190, [0x01000000, 0xE40065E2])
            treatment = native_reader.read_filter(client, entry)
            self.assertEqual(control['non_inside_cache_words'], treatment['non_inside_cache_words'])
            self.assertEqual(treatment['predicates']['identifier'], 0xE40065E2)
            self.assertEqual(control['predicates']['third_operation'], 0)
            self.assertEqual(treatment['predicates']['third_operation'], 1)
            client.put(resource + 0x194, [0])
            with self.assertRaisesRegex(RuntimeError, 'fixed e40065e2'):
                native_reader.read_filter(client, entry)
            client.put(resource + 0x190, [0x02000000, 0xE40065E2])
            with self.assertRaisesRegex(RuntimeError, 'Operation0/1'):
                native_reader.read_filter(client, entry)

    def test_loaded_callback_must_be_exact_effect_evaluator(self):
        memory = {0x01AA4858: 0x60001000, 0x60001000: 1,
                  0x60001004: 0x80800623, 0x60001008: 0x01801000,
                  0x01801000: 0x00581308, 0x01801004: 0x01891798}
        class Client:
            def read(self, _op, address):
                return memory[address]
            def read_many(self, requests):
                return [memory[address] for _, address in requests]
        self.assertEqual(native_reader.read_registration(Client())['code'], 0x00581308)
        memory[0x01801000] += 4
        with self.assertRaisesRegex(RuntimeError, 'exact native source'):
            native_reader.read_registration(Client())

    def test_actual_five_writer_receipts_and_two_positive_gates(self):
        replay = Replay()
        result = replay.run()
        self.assertEqual(replay.qualifications, [(None, False), (0, True)])
        self.assertEqual([action for _, action, _ in replay.calls],
                         ['capture', 'setup', 'publish', 'publish', 'publish', 'restore'])
        self.assertEqual(result['original'], host.state(None))
        self.assertTrue(replay.cleanup['wrote'] and replay.cleanup['native_original_ready'])
        self.assertIsNone(replay.current)

    def test_uncertain_B_never_resends_or_restores(self):
        replay = Replay('B-Exclude')
        with self.assertRaisesRegex(RuntimeError, 'uncertain transport'):
            replay.run()
        self.assertTrue(replay.cleanup['publication_uncertain'])
        self.assertFalse(replay.cleanup['wrote'])
        self.assertNotIn('restore', [action for _, action, _ in replay.calls])

    def test_known_B_image_failure_has_immediate_guarded_original_cleanup(self):
        replay = Replay('measure-B')
        with self.assertRaisesRegex(RuntimeError, 'image failure'):
            replay.run()
        self.assertEqual(replay.calls[-1][1], 'restore')
        self.assertTrue(replay.cleanup['wrote'])
        self.assertIsNone(replay.current)

    def test_pre_setup_missing_positive_gate_submits_nothing(self):
        replay = Replay()
        def refuse(_identifier, _freeze):
            raise host.SetupNotReady('fixture lacks independent Darkness or readable Shielded')
        replay.qualify = refuse
        with self.assertRaises(host.SetupNotReady):
            replay.run()
        self.assertEqual(replay.calls, [])

    def test_Shielded_membership_and_cardinality_can_change(self):
        a = native_fixture()
        b = copy.deepcopy(a)
        a['eligible']['identifiers'].append(0x0D3C3FB0)
        a['eligible']['selected'].append(dict(identifier=0x0D3C3FB0, source_handle=0x80AABB23))
        b['eligible']['objects'].append(dict(unrelated='different raw chain/list fixture'))
        self.assertEqual(host.held_observation(a), host.held_observation(b))

    def test_independent_Darkness_handle_drift_is_held(self):
        a = native_fixture()
        b = copy.deepcopy(a)
        b['eligible']['selected'][0]['object_handle'] ^= 1
        self.assertNotEqual(host.held_observation(a), host.held_observation(b))

    def test_zero_present_or_incomplete_stream_cannot_be_positive_gate(self):
        for field in ('zero_absent', 'native_exhausted', 'qualified'):
            value = native_fixture()
            value['eligible'][field] = False
            with self.assertRaisesRegex(RuntimeError, 'complete eligible stream'):
                host.held_observation(value)


if __name__ == '__main__':
    unittest.main(verbosity=2)
