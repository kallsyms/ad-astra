#!/usr/bin/env python3
"""Offline source-fixture regressions for the private read-only ID query."""
import copy
import hashlib
import json
from pathlib import Path
import struct
import sys
import unittest

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parents[2] / 'tools'))
import read_player_effect_identifiers as effect

FIXTURES = HERE / 'effect-identifier-source001'
RAW_METADATA = (FIXTURES / '80aac612_ref-8080058a_type-10_subtype-00.bin').read_bytes()
RAW_COMPONENT = (FIXTURES / '8108e0f8_ref-80800861_type-10_subtype-00.bin').read_bytes()
assert hashlib.sha256(RAW_METADATA).hexdigest() == 'af65c39500d524ec3176ea132233e4f54ae1d7968236d30604721f0d860e6460'
assert hashlib.sha256(RAW_COMPONENT).hexdigest() == '3d4434ee2e1b3d11ca117ebacd9cd51f8ece794ef09845daeb23f979bdf7495c'


def words(raw):
    return list(struct.unpack('>' + 'I' * (len(raw) // 4), raw))


def query_hash(guid, seed):
    # Test setup uses explicit native002049e0 arithmetic, not helper output.
    value = ((guid ^ seed) + (guid << 4)) & 0xFFFFFFFF
    value ^= value >> 10
    value = (value + (value << 7)) & 0xFFFFFFFF
    return value ^ (value >> 13)


def entity_blob(rows, guid=0x12345678):
    data = [0] * 128
    data[0], data[2] = 512, 0x80800906
    data[10:16] = [42, 4, 0x40, 0, 0x78, len(rows)]
    bucket = query_hash(guid, 42) & 3
    data[0x80 // 4 + bucket * 2:0x80 // 4 + bucket * 2 + 2] = [guid, len(rows)]
    for index, row in enumerate(rows):
        data[0xC0 // 4 + index * 7:0xC0 // 4 + index * 7 + 7] = row
    return data


class Memory:
    """Explicit sparse words: unexpected addresses fail instead of reading zero."""
    def __init__(self):
        self.data = {}

    def put(self, address, values):
        for index, value in enumerate(values):
            self.data[address + index * 4] = value & 0xFFFFFFFF

    def read_many(self, requests):
        assert all(op == 'read32' for op, _ in requests)
        return [self.data[address] for _, address in requests]


class Fixture:
    def __init__(self):
        self.memory = Memory()
        self.guardian = 0x12340001
        self.object_handle = 0x4001
        self.root = 0x60000000
        self.guid = 0x12345678
        self.entity_definition = 0x80AA9A13
        self.component = 0x8108E0F8
        self.metadata = 0x80AAC612
        self.context = dict(guardian=self.guardian, current=0, process=[42, 100],
                            character='200000000ef35ec8', candidate='fixed-owned')
        self.memory.put(0x01896D50, [0x02000000])
        self.memory.put(0x02000000, [0x02100000])
        self.memory.put(0x01A1D9E8, [0x10000000, 0xC0, 8192])
        self.memory.put(0x10000000 + 0xC0 + 0x0C, [self.guardian])
        self.memory.put(0x10000000 + 0xC0 + 0x3C, [self.object_handle])
        self.memory.put(0x018F2580, [0x01BDAEC8])
        self.memory.put(0x01BDAEC8, [effect.INTERFACE])
        self.asset(effect.INTERFACE, 0x72000000, [8, self.guid])
        self.slot = self.asset(self.object_handle, self.root, [0, self.entity_definition, 0xC, 0x80800906, 0, 0])
        self.memory.put(self.slot + 0x14, [effect.INVALID])
        pool = [0] * 10
        pool[2:5] = [self.storage(self.object_handle), 0x18, 8192]
        pool[9] = effect.INVALID
        self.memory.put(0x01A21CB0, pool)
        # Actual176-byte installed metadata; only the loader's OPD/adjustment
        # cells are synthetic runtime fixture values, never a live claim.
        metadata = words(RAW_METADATA)
        metadata[0x48 // 4:0x50 // 4] = [0x01801000, 0]
        self.asset(self.metadata, 0x72001000, metadata)
        self.memory.put(0x01801000, [0x004A0CB4, 0x01891798])
        self.asset(self.component, 0x72002000, words(RAW_COMPONENT))
        self.set_rows([self.row()])
        self.memory.put(self.root + 0xB0, [self.component, 0x298])

    @staticmethod
    def storage(handle):
        return 0x30000000 + effect.resource_bank(handle) * 0x40000

    def asset(self, handle, address, values):
        descriptor = 0x02100000 + effect.resource_bank(handle) * 64
        storage = self.storage(handle)
        self.memory.put(descriptor + 0x10, [storage])
        self.memory.put(descriptor + 0x30, [0x18, effect.INVALID])
        slot = storage + (handle & 0x1FFF) * 0x18
        self.memory.put(slot, [0] * 6)
        self.memory.put(slot + 8, [(slot - address) & effect.INVALID])
        self.memory.put(address, values)
        return slot

    def row(self, mask=0, priority=0, runtime=0xB0, component=None):
        # Shape from original sword-effect-live-af.json: export view2dc differs
        # from adjusted This's own definition root298 by44.
        return [mask, runtime, priority & effect.INVALID, 0x8080255D,
                self.component if component is None else component, 0x2DC, self.metadata]

    def set_rows(self, rows):
        self.asset(self.entity_definition, 0x72003000, entity_blob(rows, self.guid))

    def run(self, context=None):
        result = {}
        effect.inspect(self.memory, self.guardian,
                       context or (lambda: copy.deepcopy(self.context)), result)
        return result


class EffectTests(unittest.TestCase):
    def setUp(self):
        self.fixture = Fixture()

    def test_actual_raw_metadata_and_component_layout(self):
        metadata = words(RAW_METADATA)
        self.assertEqual(metadata[:5], [176, 0x8080212A, effect.INTERFACE, 8, 16])
        self.assertEqual(words(RAW_COMPONENT)[(0x298 + 8) // 4], effect.DEFINITION_CLASS)
        self.assertEqual(words(RAW_COMPONENT)[0x2EC // 4], effect.DARKNESS)

    def test_complete_positive_uses_adjusted_root_not_export_view(self):
        result = self.fixture.run()
        self.assertTrue(result['qualified'] and result['ready'] and result['native_exhausted'])
        self.assertEqual(result['identifiers'], [effect.DARKNESS])
        receiver = result['selected'][0]
        self.assertEqual(receiver['source_offset'], 0x298)
        self.assertEqual(receiver['export']['words'][5], 0x2DC)
        self.assertEqual(receiver['definition_root'] + 0x54, 0x720022EC)

    def test_signed_asset_bank_and_high_asset_address(self):
        self.assertEqual(effect.resource_bank(0x80AA9A13), 0x554)
        self.assertEqual(effect.resource_bank(0x80A6A022), 0x535)
        self.assertGreater(self.fixture.run()['selected'][0]['definition_root'], 0x70000000)

    def test_slot_link_is_not_compacted_root_mask(self):
        self.assertEqual(self.fixture.memory.data[self.fixture.root + 0x14], 0)
        self.assertEqual(self.fixture.run()['objects'][0]['next_handle'], effect.INVALID)

    def test_mask_filters_before_callback(self):
        f = self.fixture
        f.set_rows([f.row(mask=0x00010001), f.row()])
        f.memory.put(f.root + 0x14, [1])  # Big-endian index1 halfword.
        result = f.run()
        self.assertEqual([r['skipped'] for r in result['objects'][0]['mask_reads']], [True, False])
        self.assertEqual(result['identifiers'], [effect.DARKNESS])

    def test_big_endian_high_halfword_mask(self):
        f = self.fixture
        f.set_rows([f.row(mask=1)])
        f.memory.put(f.root + 0x14, [0x00010000])
        result = f.run()
        self.assertEqual(result['identifiers'], [])
        self.assertFalse(result['ready'])

    def test_negative_mask_index_is_guard_refusal(self):
        self.fixture.set_rows([self.fixture.row(mask=0xFFFF0001)])
        with self.assertRaisesRegex(RuntimeError, 'mask index'):
            self.fixture.run()

    def test_zero_later_in_same_complete_stream_refuses_ready(self):
        f = self.fixture
        zero_handle = 0x8108E0F0
        zero = words(RAW_COMPONENT)
        zero[0x298 // 4], zero[0x2EC // 4] = zero_handle, 0
        f.asset(zero_handle, 0x72004000, zero)
        f.memory.put(f.root + 0xC0, [zero_handle, 0x298])
        f.set_rows([f.row(), f.row(runtime=0xC0, component=zero_handle)])
        result = f.run()
        self.assertEqual(result['identifiers'], [effect.DARKNESS, 0])
        self.assertFalse(result['ready'])

    def test_unknown_later_receiver_prevents_absence_claim(self):
        f = self.fixture
        row = f.row()
        row[3] = 0x80800000
        f.set_rows([f.row(), row])
        with self.assertRaisesRegex(RuntimeError, 'receiver class'):
            f.run()

    def test_second_owned_object_is_not_ignored_after_positive_match(self):
        f = self.fixture
        handle, root, definition = 0x4002, 0x60001000, 0x80AA9A14
        zero_handle = 0x8108E0F0
        zero = words(RAW_COMPONENT)
        zero[0x298 // 4], zero[0x2EC // 4] = zero_handle, 0
        f.asset(zero_handle, 0x72004000, zero)
        f.asset(definition, 0x72005000,
                entity_blob([f.row(component=zero_handle)], f.guid))
        slot = f.asset(handle, root, [0, definition, 0xC, 0x80800906, 0, 0])
        f.memory.put(slot + 0x14, [effect.INVALID])
        f.memory.put(root + 0xB0, [zero_handle, 0x298])
        f.memory.put(f.slot + 0x14, [handle])
        result = f.run()
        self.assertEqual([o['handle'] for o in result['objects']], [0x4001, 0x4002])
        self.assertEqual(result['identifiers'], [effect.DARKNESS, 0])
        self.assertFalse(result['ready'])

    def test_flag2_object_is_skipped_by_native_query(self):
        self.fixture.memory.put(self.fixture.root, [2])
        result = self.fixture.run()
        self.assertEqual(result['identifiers'], [])
        self.assertFalse(result['ready'])

    def test_wrong_installed_query_schema_refuses(self):
        self.fixture.memory.put(0x01BDAEC8, [effect.INTERFACE + 1])
        with self.assertRaisesRegex(RuntimeError, 'query schema'):
            self.fixture.run()

    def test_declared_entity_blob_length_does_not_replace_class_check(self):
        self.fixture.memory.put(0x72003000 + 8, [0x80800000])
        with self.assertRaisesRegex(RuntimeError, 'entity-definition blob'):
            self.fixture.run()

    def test_native_mode0_is_current_row_merge_and_tie_first(self):
        records = [dict(current=0, exports=[dict(words=[0, 0, x]) for x in [5, 0xFFFFFFFF]]),
                   dict(current=0, exports=[dict(words=[0, 0, x]) for x in [3, 2]])]
        order = []
        while (index := effect.selected_record(records)) is not None:
            record = records[index]
            order.append((index, effect.signed(record['exports'][record['current']]['words'][2])))
            record['current'] += 1
            if record['current'] == len(record['exports']):
                record['current'] = None
        self.assertEqual(order, [(0, 5), (1, 3), (1, 2), (0, -1)])
        self.assertEqual(effect.selected_record([dict(current=0, exports=[dict(words=[0, 0, 1])])] * 2), 0)

    def test_intmin_current_row_is_not_called(self):
        self.fixture.set_rows([self.fixture.row(priority=0x80000000)])
        result = self.fixture.run()
        self.assertEqual(result['selected'], [])
        self.assertEqual(result['unselected_current_rows'], [dict(handle=0x4001, index=0)])

    def test_adjustment_is_applied_before_source_pair(self):
        f = self.fixture
        f.memory.put(0x72001000 + 0x4C, [4])
        f.memory.put(f.root + 0xB4, [f.component, 0x298])
        self.assertEqual(f.run()['selected'][0]['adjusted'], f.root + 0xB4)

    def test_low_bit_virtual_dispatch_uses_adjusted_this(self):
        f = self.fixture
        f.memory.put(0x72001000 + 0x48, [1])
        f.memory.put(f.root + 0xB0, [0x61000000, 0])
        f.memory.put(0x61000000, [0x01801000])
        # A virtual receiver's first word is a vtable, while004a0cb4 requires
        # the first word to be its source resource. Such a layout is outside
        # this concrete callback's source-pair guard, despite valid dispatch.
        with self.assertRaisesRegex(RuntimeError, 'exported component'):
            f.run()

    def test_callback_and_toc_are_exact(self):
        self.fixture.memory.put(0x01801000, [0x004A0CB8, 0x01891798])
        with self.assertRaisesRegex(RuntimeError, 'callback/TOC'):
            self.fixture.run()

    def test_wrong_definition_view_cannot_supply_identifier(self):
        self.fixture.memory.put(self.fixture.root + 0xB0 + 4, [0x2DC])
        with self.assertRaisesRegex(RuntimeError, 'definition root'):
            self.fixture.run()

    def test_truncated_metadata_method_array_refuses(self):
        self.fixture.memory.put(0x72001000 + 0x0C, [64])
        with self.assertRaisesRegex(RuntimeError, 'declared metadata extent'):
            self.fixture.run()

    def test_full_owner_mismatch_refuses_and_retains_final_context(self):
        f = self.fixture
        f.memory.put(0x10000000 + 0xC0 + 0x0C, [f.guardian + 1])
        result = {}
        with self.assertRaisesRegex(RuntimeError, 'full owned entity'):
            effect.inspect(f.memory, f.guardian, lambda: dict(f.context), result)
        self.assertIn('context_after', result)
        self.assertFalse(result['qualified'])

    def test_final_changed_owner_refuses(self):
        f = self.fixture
        contexts = iter([f.context, dict(f.context, guardian=f.guardian + 1)])
        result = {}
        with self.assertRaisesRegex(RuntimeError, 'context changed'):
            effect.inspect(f.memory, f.guardian, lambda: copy.deepcopy(next(contexts)), result)
        self.assertFalse(result['qualified'])
        self.assertEqual(result['context_after']['guardian'], f.guardian + 1)

    def test_final_changed_source_is_not_hidden_by_cached_blob(self):
        f = self.fixture
        calls = 0
        original = f.memory.read_many
        def changed(requests):
            nonlocal calls
            calls += 1
            result = original(requests)
            if any(address == 0x720022EC for _, address in requests):
                f.memory.data[0x720022EC] ^= 1
            return result
        f.memory.read_many = changed
        with self.assertRaisesRegex(RuntimeError, 'metadata changed during read'):
            f.run()

    def test_cyclic_chain_never_proves_zero_absent(self):
        self.fixture.memory.put(self.fixture.slot + 0x14, [self.fixture.object_handle])
        with self.assertRaisesRegex(RuntimeError, 'cyclic'):
            self.fixture.run()

    def test_complete_owned_chain_can_exceed_inherited_sixteen_object_cap(self):
        f = self.fixture
        previous = f.slot
        for index in range(2, 19):
            handle, root = 0x4000 + index, 0x60000000 + index * 0x1000
            slot = f.asset(handle, root, [2, 0, 0xC, 0x80800906, 0, 0])
            f.memory.put(previous + 0x14, [handle])
            f.memory.put(slot + 0x14, [effect.INVALID])
            previous = slot
        result = f.run()
        self.assertEqual(len(result['objects']), 18)
        self.assertTrue(result['qualified'] and result['ready'])

    def test_retained_prefix_bytes_allow_full_primary_definition_recheck(self):
        f = self.fixture
        # First live refusal retained128172B of reads, including a30488B
        # primary definition. This is budget math, not a fabricated game blob.
        f.memory.put(0x73000000, [42] * (30488 // 4))
        read = effect.Reads(f.memory)
        read.bytes = 128172
        self.assertEqual(len(read.words(0x73000000, 30488 // 4)), 30488 // 4)
        self.assertGreater(read.bytes, 128 * 1024)


if __name__ == '__main__':
    unittest.main(verbosity=2)
