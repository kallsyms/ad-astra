#!/usr/bin/env python3
"""Focused synthetic fixtures for the thin owned/source callback only."""
from pathlib import Path
import sys
import unittest
from unittest.mock import patch

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parents[2] / 'tools'))
import crota_effect_identifier_context as context


class Fixture:
    def __init__(self):
        self.expected = dict(process=[42, 100], guardian=0x12340001,
                             character=0x200000000EF35EC8)
        self.data = {0x01ABC8AC: 0x60000100, 0x60000190: 0}
        self.entries = {}
        for ordinal, key in enumerate((context.DARKNESS_HOLDER, context.DARKNESS_FILTER)):
            resource, sensor = 0x60100000 + ordinal * 0x1000, 0x60200000 + ordinal * 0x1000
            for address in (resource, sensor):
                self.put(address, [0] * 256)
            holder = key[1] == 24
            self.put(resource, [0, 0x400, 0])
            self.put(resource + 0x104, [100 + ordinal])
            self.put(sensor, [0xF72ADF7F, key[1] << 24 | key[2],
                              0x8080048A if holder else 0xFFFFFFFF,
                              0x8080065C if holder else 0x80800750])
            if holder:
                self.put(resource + 0x110, [0, 0, 0xF72ADF7F, 0x2100005D, 0xFFFFFFFF])
            else:
                self.put(resource + 0x110, [1])
                self.put(resource + 0x120, [0x808008F2])
            self.entries[key[2]] = dict(key=key[0], variant=key[1], index=key[2],
                                        resource_address=resource, sensor_address=sensor,
                                        resource_handle=7 + ordinal,
                                        auth_schema='8080065c' if holder else '80800750',
                                        sense_schema='8080048a' if holder else None)
        self.bound = context.bindings(dict(registry_address=0x60300000,
                                           sensors=list(self.entries.values())))

    def put(self, address, values):
        for index, value in enumerate(values):
            self.data[address + index * 4] = value

    def read_many(self, requests):
        return [self.read(op, address) for op, address in requests]

    def read(self, op, address):
        if op == 'read8':
            return self.data[address & ~3] >> (24 - 8 * (address & 3)) & 255
        assert op == 'read32'
        return self.data[address]

    @staticmethod
    def query_string(name):
        return {'uuid': context.UUID, 'id': 'NPUB31202', 'game-version': '01.24'}[name]

    @staticmethod
    def status():
        return dict(status='running')

    def run(self):
        def pair(_client, _registry, _key, index, _static):
            entry = self.entries[index]
            return dict(pair=[entry['resource_handle'], 0, 0], receiver=entry['resource_address'])
        sensors = {100: self.entries[52]['sensor_address'],
                   101: self.entries[93]['sensor_address']}
        with patch.object(context, 'process_identity', return_value=(42, 100)), \
             patch.object(context, 'verify_peer'), \
             patch.object(context, 'player_snapshot', return_value=({}, self.expected['guardian'])), \
             patch.object(context, 'read_player_candidates', return_value={'fixed-owned': True}), \
             patch.object(context.volume, 'source_pair', side_effect=pair), \
             patch.object(context.volume, 'resource', side_effect=lambda _c, h: {'address': sensors[h]}):
            return context.context(self, self.expected, self.bound)


class ContextTests(unittest.TestCase):
    def test_valid_callback_holds_independent_sources_without_effect_list(self):
        result = Fixture().run()
        self.assertEqual(result['guardian'], 0x12340001)
        self.assertEqual(len(result['independent_darkness_sources']), 2)
        self.assertNotIn('identifiers', result)
        self.assertNotIn('selected', result)

    def test_display_and_darkness_are_distinct_references(self):
        f = Fixture()
        f.data[f.entries[52]['resource_address'] + 0x11C] = 0x2100005E
        with self.assertRaisesRegex(RuntimeError, 'filter93'):
            f.run()

    def test_holder_target_list_must_stay_absent(self):
        f = Fixture()
        f.data[f.entries[52]['resource_address'] + 0x120] = 0
        with self.assertRaisesRegex(RuntimeError, 'absent Targets'):
            f.run()

    def test_independent_filter_count_and_operation(self):
        for offset, value in ((0x110, 2), (0x130, 0x01000000)):
            f = Fixture()
            f.data[f.entries[93]['resource_address'] + offset] = value
            with self.assertRaisesRegex(RuntimeError, 'single PlayerInclude'):
                f.run()

    def test_pending_independent_source_refuses(self):
        f = Fixture()
        f.data[f.entries[52]['resource_address'] + 0x17C] = 0x01000000
        with self.assertRaisesRegex(RuntimeError, 'dispatch is pending'):
            f.run()

    def test_changed_source_binding_refuses(self):
        f = Fixture()
        f.bound['entries'][str(context.DARKNESS_HOLDER)]['resource_handle'] ^= 1
        with self.assertRaisesRegex(RuntimeError, 'resource/source binding'):
            f.run()

    def test_changed_map_refuses(self):
        f = Fixture()
        f.data[0x60000190] = 8
        with self.assertRaisesRegex(RuntimeError, 'Current0'):
            f.run()

    def test_paused_game_is_not_ready(self):
        f = Fixture()
        f.status = lambda: dict(status='paused')
        with self.assertRaisesRegex(RuntimeError, 'identity/readiness'):
            f.run()

    def test_uninterpreted_cache_words_remain_in_held_context(self):
        f = Fixture()
        before = f.run()
        f.data[f.entries[93]['resource_address'] + 0x200] = 123
        after = f.run()
        self.assertNotEqual(before, after)
        before['independent_darkness_sources'][str(context.DARKNESS_FILTER)]['cache_words'][0xF0 // 4] = 123
        self.assertEqual(before, after)


if __name__ == '__main__':
    unittest.main(verbosity=2)
