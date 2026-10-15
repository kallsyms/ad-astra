"""Nonlethal assistance must preserve shields and reject stale observations."""
import copy
import io
import json
from pathlib import Path
import struct
import sys
import unittest
from unittest.mock import Mock

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import rpcs3_enemy_vitality as enemy


def float_word(value):
    return struct.unpack('>I', struct.pack('>f', value))[0]


class EnemyVitalityTest(unittest.TestCase):
    def setUp(self):
        evidence = Path(__file__).resolve().parents[2] / 'captures/ps3/analysis/20261007-encounter-workflow/crota-body-vitality-storage.json'
        layout = json.loads(evidence.read_text())
        self.contract = dict(body=layout['authored_binding']['body_pool_index'], pools=2,
                             offsets=[int(layout['runtime_storage'][key][index], 16)
                                      for index in range(2) for key in
                                      ('observed_body_relative_offsets', 'observed_shield_relative_offsets')])
        # Authority body/shield followed by local body/shield. The shield is
        # intentionally distinct: accidentally selecting it must be observable.
        self.before = dict(component=0x60469F20, target={'owner': 570131163},
                           fractions=[0.8, 0.6, 0.8, 0.6],
                           words=[float_word(v) for v in (0.8, 0.6, 0.8, 0.6)])
        self.client = Mock()
        self.log = io.StringIO()

    def run_write(self, observations, remaining=0.01):
        probe = Mock()
        probe.read.side_effect = observations
        enemy.lower_body(self.client, probe, self.contract, remaining, self.log)

    def after(self):
        result = copy.deepcopy(self.before)
        for index in (0, 2):
            result['words'][index] = float_word(0.01)
        return result

    def test_only_body_storages_change(self):
        self.run_write([self.before, self.before, self.after()])
        self.client.write_many.assert_called_once_with([
            ('write32', 0x6046A3D0, float_word(0.01)),
            ('write32', 0x6046A424, float_word(0.01))])
        self.assertEqual([json.loads(line)['status'] for line in self.log.getvalue().splitlines()],
                         ['planned', 'written'])

    def test_invalid_or_lethal_fraction_never_writes(self):
        for value in (0, -0.1, 1, float('nan'), float('inf'), 1e-100):
            with self.subTest(value=value), self.assertRaises(ValueError):
                self.run_write([], value)
        self.client.write_many.assert_not_called()

    def test_dead_or_healing_target_never_writes(self):
        for value in (0, 0.005, 0.01):
            state = copy.deepcopy(self.before)
            state['fractions'][2] = enemy.fractions([float_word(value)])[0]
            with self.subTest(value=value), self.assertRaises(RuntimeError):
                self.run_write([state])
        self.client.write_many.assert_not_called()

    def test_changed_target_or_pool_never_writes(self):
        for key, value in [('target', {'owner': 42}), ('component', 0x60469000), ('words', [0] * 4)]:
            current = dict(self.before, **{key: value})
            with self.subTest(key=key), self.assertRaises(RuntimeError):
                self.run_write([self.before, current])
        self.client.write_many.assert_not_called()

    def test_write_failure_is_journaled_and_not_retried(self):
        self.client.write_many.side_effect = TimeoutError('unknown write outcome')
        with self.assertRaises(TimeoutError):
            self.run_write([self.before, self.before])
        self.client.write_many.assert_called_once()
        self.assertEqual(json.loads(self.log.getvalue().splitlines()[-1])['status'], 'failed')

    def test_shield_change_fails_readback_without_retry(self):
        after = self.after()
        after['words'][1] = float_word(0.01)
        with self.assertRaises(RuntimeError):
            self.run_write([self.before, self.before, after])
        self.client.write_many.assert_called_once()

    def test_invalid_live_pool_rejected(self):
        for value in (-0.1, float('nan'), float('inf'), 1.1):
            with self.subTest(value=value), self.assertRaises(RuntimeError):
                enemy.fractions([float_word(value)])


class NamedSectionVitalityTest(unittest.TestCase):
    def setUp(self):
        self.contract = dict(body=0, pools=3, offsets=[1200, 1204, 1208, 1284, 1324, 1364],
                             sections=[dict(name=enemy.BODY_NAME, kind=0, pool=0),
                                       dict(name=0xCD887E07, kind=3, pool=1),
                                       dict(name=0xC172FC31, kind=0, pool=2)])
        self.before = dict(component=0x60469F20, target={'owner': 268140700},
                           pid=35, starttime=922500832, owner=268140700, handle=570084197,
                           fractions=[0.9, 0.6, 0.5, 0.9, 0.6, 0.5],
                           words=[float_word(v) for v in (0.9, 0.6, 0.5, 0.9, 0.6, 0.5)])
        self.client = Mock()
        self.log = io.StringIO()

    def after(self):
        result = copy.deepcopy(self.before)
        for index in (2, 5):
            result['words'][index] = float_word(0.01)
        return result

    def write(self, observations, name=0xC172FC31, remaining=0.01):
        probe = Mock()
        probe.read.side_effect = observations
        enemy.lower_section(self.client, probe, self.contract, remaining, self.log, name)

    def test_exact_section_preserves_body_shield_and_all_other_pools(self):
        self.write([self.before, self.before, self.after()])
        self.client.write_many.assert_called_once_with([
            ('write32', self.before['component'] + 1208, float_word(0.01)),
            ('write32', self.before['component'] + 1364, float_word(0.01))])
        planned, written = [json.loads(line) for line in self.log.getvalue().splitlines()]
        self.assertEqual((planned['section_name'], planned['selected_pool']), ('c172fc31', 2))
        self.assertEqual(written['status'], 'written')

    def test_missing_wrong_kind_ambiguous_alias_or_invalid_pool_never_writes(self):
        original = copy.deepcopy(self.contract)
        variants = [dict(name=0xC172FC31, kind=1, pool=2),
                    dict(name=0xC172FC31, kind=4, pool=2),
                    dict(name=0xC172FC31, kind=0, pool=3),
                    dict(name=0xC172FC31, kind=0, pool=-1)]
        for section in variants:
            self.contract = copy.deepcopy(original)
            self.contract['sections'][-1] = section
            with self.subTest(section=section), self.assertRaises(ValueError):
                self.write([])
        for section in [original['sections'][-1], dict(name=42, kind=3, pool=2)]:
            self.contract = copy.deepcopy(original)
            self.contract['sections'].append(section)
            with self.subTest(alias=section), self.assertRaises(ValueError):
                self.write([])
        self.contract = original
        for name in (0, -1, 0x100000000, 0xCD887E07):
            with self.subTest(name=name), self.assertRaises(ValueError):
                self.write([], name=name)
        self.client.write_many.assert_not_called()

    def test_engine_selection_matches_independent_resource_spans(self):
        path = Path(__file__).resolve().parents[2] / 'testdata/research/ps3/analysis/20261009-dreadnaught-trials/shield-tank-engine-section-storage.json'
        fixture = json.loads(path.read_text())
        sections = [dict(name=int(row['name_span']['hex'], 16),
                         kind=int(row['kind_span']['hex'], 16),
                         pool=int(row['pool_span']['hex'], 16))
                    for row in fixture['sections']]
        contract = dict(self.contract, pools=17, sections=sections)
        self.assertEqual(enemy.selected_section(contract, 0xC172FC31), (2, 0xC172FC31))
        self.assertEqual(enemy.selected_section(contract), (0, enemy.BODY_NAME))

    def test_dead_body_dead_section_and_healing_never_write(self):
        for index, value in [(0, 0), (3, 0), (2, 0), (5, 0), (2, 0.005), (5, 0.01)]:
            state = copy.deepcopy(self.before)
            state['fractions'][index] = enemy.fractions([float_word(value)])[0]
            with self.subTest(index=index, value=value), self.assertRaises(RuntimeError):
                self.write([state])
        for value in (0, -1, 1, float('nan'), float('inf'), 1e-100):
            with self.subTest(value=value), self.assertRaises(ValueError):
                self.write([], remaining=value)
        self.client.write_many.assert_not_called()

    def test_lifetime_change_before_write_is_rejected(self):
        for field in ('pid', 'starttime', 'owner', 'handle', 'component'):
            changed = dict(self.before, **{field: self.before[field] + 1})
            with self.subTest(field=field), self.assertRaises(RuntimeError):
                self.write([self.before, changed])
        self.client.write_many.assert_not_called()

    def test_changed_other_pool_or_lifetime_after_write_is_not_retried(self):
        changed = self.after()
        changed['words'][0] = float_word(0.8)
        observations = [changed, dict(self.after(), starttime=922500833)]
        for after in observations:
            self.client.reset_mock()
            with self.subTest(after=after), self.assertRaises(RuntimeError):
                self.write([self.before, self.before, after])
            self.client.write_many.assert_called_once()
            self.assertEqual(json.loads(self.log.getvalue().splitlines()[-1])['status'], 'failed')

    def test_uncertain_section_write_is_journaled_without_retry(self):
        self.client.write_many.side_effect = TimeoutError('possibly applied')
        with self.assertRaises(TimeoutError):
            self.write([self.before, self.before])
        self.client.write_many.assert_called_once()
        self.assertEqual(json.loads(self.log.getvalue().splitlines()[-1])['status'], 'failed')


if __name__ == '__main__':
    unittest.main()
