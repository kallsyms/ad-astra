import gzip
import json
from pathlib import Path
import struct
import unittest
from unittest.mock import Mock, patch

import roi_siva_carry_observe as observer


class MemoryFixture:
    def __init__(self):
        self.bytes = {}
        self.components = {}

    def put(self, address, layout, *values):
        for offset, value in enumerate(struct.pack('<' + layout, *values)):
            self.bytes[address + offset] = value

    def read(self, address, layout):
        size = struct.calcsize('<' + layout)
        try:
            data = bytes(self.bytes[address + offset] for offset in range(size))
        except KeyError as error:
            raise ValueError('unreadable fixture memory') from error
        return struct.unpack('<' + layout, data)

    def u32(self, address):
        return self.read(address, 'I')[0]

    def pointer(self, address):
        return self.read(address, 'Q')[0]

    def resolve(self, handle):
        return self.components[handle]


def descriptor(handle, displacement, kind):
    return struct.pack('<24xI4xqI4x', handle, displacement, kind)


class VoltageOwnerTest(unittest.TestCase):
    def test_only_the_current_full_owner_handle_produces_a_cue(self):
        memory = Mock()
        pool, base, handle, owner = 0x100000, 0x201000000, 0x13fa0007, 0x15130009
        index = handle & 8191
        slots = bytearray(8192 * 0x20)
        struct.pack_into('<Q', slots, index * 0x20 + 8,
                         (pool + index * 0x20 - base) % (1 << 64))
        memory.pointer.return_value = pool
        memory.u32.return_value = 0x20
        memory.resolve.return_value = base
        player = {'owner': owner}
        for actual_owner, expected_count in ((owner, 1), (owner + 0x10000, 0)):
            with self.subTest(owner=actual_owner):
                header = bytearray(48)
                struct.pack_into('<I4xQI', header, 0, observer.MAX_VOLTAGE,
                                 *observer.MAX_VOLTAGE_VIEW)
                struct.pack_into('<III', header, 0x24, handle, 0xffffffff, actual_owner)
                reads = {observer.ACCESSORS + 0x28: (-1,), pool: (slots,), base: (header,)}
                memory.read.side_effect = lambda address, layout: reads[address]
                with patch.object(observer, 'object_row', side_effect=lambda _, h: (h,)):
                    observed = observer.sample(memory, player)
                self.assertTrue(observed['coherent'])
                self.assertEqual(len(observed['guardian_max_voltage']), expected_count)


class CannonSourceTest(unittest.TestCase):
    def test_elements_follow_distinct_installed_allocations(self):
        logs = Path(__file__).resolve().parents[2] / 'progress_logs' / 'ps4-port'
        with gzip.open(logs / 'roi-raid-aksis-carry-source-v4.json.gz', 'rt') as source:
            cannons = json.load(source)['cannons']
        with gzip.open(logs / 'roi-raid-aksis-projectile-source-v5.json.gz', 'rt') as source:
            projectiles = json.load(source)['damage_impulses']
        self.assertEqual(observer.CANNON_CARRIES, {
            int(row['carry_component'], 16): element for element, row in cannons.items()})
        self.assertEqual(observer.CANNON_PROJECTILES, {
            int(row['projectile_component'], 16): element for element, row in projectiles.items()})
        self.assertEqual(len({row['carried_entity'] for row in cannons.values()}), 1)


class CannonLockoutObservationTest(unittest.TestCase):
    def test_release_component_is_the_thirty_second_source(self):
        logs = Path(__file__).resolve().parents[2] / 'progress_logs' / 'ps4-port'
        contract = json.loads((logs / 'roi-raid-aksis-lockout-source.json').read_text())
        release = contract['effects'][f'{observer.CANNON_RELEASE_LOCKOUT:08x}']
        charge = contract['effects']['817ec398']
        self.assertEqual(observer.CANNON_RELEASE_LOCKOUT_VIEW,
                         (release['view'], int(release['schema'], 16)))
        self.assertEqual(release['identifier'], charge['identifier'])
        self.assertEqual(release['constants'], [30.0] * 4)
        self.assertEqual(charge['constants'], [-1.0] * 4)

    def test_only_aksis_and_exact_release_component_on_owned_life(self):
        memory = Mock()
        pool, base, handle, owner = 0x100000, 0x201000000, 0x13fa0007, 0x15130009
        index = handle & 8191
        slots = bytearray(8192 * 0x20)
        struct.pack_into('<Q', slots, index * 0x20 + 8,
                         (pool + index * 0x20 - base) % (1 << 64))
        memory.pointer.return_value = pool
        memory.u32.return_value = 0x20
        memory.resolve.return_value = base
        release = observer.CANNON_RELEASE_LOCKOUT
        trials = (
            ('exact release', True, release, 600, owner, 1),
            ('other scene', False, release, 600, owner, None),
            ('shared identifier', True, 0x817EC398, 600, owner, 0),
            ('replaced life', True, release, 600, owner + 0x10000, 0),
            ('different view', True, release, 720, owner, 0),
        )
        for name, aksis, definition, view, actual_owner, expected_count in trials:
            with self.subTest(name=name):
                header = bytearray(48)
                struct.pack_into('<I4xQI', header, 0, definition, view, 0x80802698)
                struct.pack_into('<III', header, 0x24, handle, 0xffffffff, actual_owner)
                reads = {observer.ACCESSORS + 0x28: (-1,), pool: (slots,), base: (header,)}
                memory.read.side_effect = lambda address, layout: reads[address]
                with patch.object(observer, 'object_row', side_effect=lambda _, h: (h,)):
                    observed = observer.sample(memory, {'owner': owner}, aksis=aksis)
                self.assertTrue(observed['coherent'])
                if expected_count is None:
                    self.assertNotIn('guardian_cannon_lockout', observed)
                else:
                    self.assertEqual(len(observed['guardian_cannon_lockout']), expected_count)


class CarrierResolverTest(unittest.TestCase):
    def setUp(self):
        self.memory = MemoryFixture()
        self.owner = 0x40FB8002
        self.kind = 0x80801111
        self.pool = 0x200810000
        self.row = self.pool + 2 * 0xF0
        self.memory.put(observer.OBJECTS + 8, 'QI', self.pool, 0xF0)
        self.memory.put(observer.OBJECT_REFERENCE_CLASS, 'I', self.kind)
        self.memory.put(self.row + 4, 'I4xI', 0, self.owner)

    def test_direct_reference_preserves_full_object_life(self):
        data = descriptor(0x40FB8300, 0x70, self.kind)
        with patch.object(observer, 'resource', return_value=self.row):
            self.assertEqual(observer.carrier_entity(self.memory, data),
                             ('live-reference', self.owner))
            # The slot now holds a different generation.
            self.memory.put(self.row + 12, 'I', self.owner + 0x10000)
            read = self.memory.read

            def inconsistent_reference(address, layout):
                if address == self.row + 4:
                    return 0, self.owner
                return read(address, layout)

            with patch.object(self.memory, 'read', side_effect=inconsistent_reference):
                self.assertEqual(observer.carrier_entity(self.memory, data),
                                 ('unresolved-reference', None))

    def test_relative_reference_requires_exact_resolved_accessor(self):
        source, component_base = 0x200800000, 0x200800040
        component = 0x14FACB83
        data = descriptor(0x21AA8310, 0, 0x80801112)
        self.memory.put(source + 0x18, 'q', 0x28)
        self.memory.put(component_base + 0x18, 'q4xI4xI', 0, component, self.owner)
        self.memory.components[component] = component_base
        with patch.object(observer, 'resource', return_value=source):
            self.assertEqual(observer.carrier_entity(self.memory, data),
                             ('live-reference', self.owner))
            self.memory.components[component] = component_base + 0x40
            self.assertEqual(observer.carrier_entity(self.memory, data),
                             ('unresolved-reference', None))

    def test_empty_and_static_are_distinct(self):
        self.assertEqual(observer.carrier_entity(self.memory, descriptor(0xFFFFFFFF, 0, 0)),
                         ('descriptor-empty', None))
        self.assertEqual(observer.carrier_entity(self.memory, descriptor(0x80AA8310, 0, 0)),
                         ('static-reference', None))

    def test_relative_reference_does_not_follow_a_cycle_forever(self):
        source = 0x200800000
        self.memory.put(source + 0x18, 'q', -0x18)
        with patch.object(observer, 'resource', return_value=source):
            self.assertEqual(observer.carrier_entity(self.memory, descriptor(1, 0, 0)),
                             ('unresolved-reference', None))


class EntityRefTest(unittest.TestCase):
    def setUp(self):
        self.memory = MemoryFixture()
        self.handle = 0x10FB831C
        index = self.handle & 8191
        bank = (self.handle >> 13) & 1023
        pool, manager, tables, table, rows = (0x201000000, 0x202000000, 0x203000000,
                                             0x204000000, 0x205000000)
        self.handle_address = pool + index * 0xF0 + 12
        self.word_address = rows + index * 0x50 + 0x14
        self.memory.put(observer.OBJECTS + 8, 'QI', pool, 0xF0)
        self.memory.put(self.handle_address, 'I', self.handle)
        self.memory.put(observer.ENTITY_REFERENCE_TABLE, 'Q', manager)
        self.memory.put(manager, 'Q8xI', tables, 0x40)
        self.memory.put(tables + bank * 0x40 + 0x18, 'Q', table)
        self.memory.put(table + 8, 'Q12xII', rows, 0x14, 0x50)
        self.memory.put(self.word_address, 'I', 0xE6B814C2)

    def test_preserves_lookup_word_and_full_handle(self):
        self.assertEqual(observer.entity_ref(self.memory, self.handle), 'c214b8e61c83fb10')

    def test_replaced_object_slot_cannot_recover_previous_entity_ref(self):
        self.memory.put(self.handle_address, 'I', self.handle + 0x01000000)
        with self.assertRaisesRegex(ValueError, 'object lifetime changed'):
            observer.entity_ref(self.memory, self.handle)

    def test_lookup_word_must_be_stable(self):
        original = self.memory.u32
        words = iter((0xE6B814C2, 0xA4C3B201))

        def read_word(address):
            return next(words) if address == self.word_address else original(address)

        with patch.object(self.memory, 'u32', side_effect=read_word):
            with self.assertRaisesRegex(ValueError, 'EntityRef lookup or object life changed'):
                observer.entity_ref(self.memory, self.handle)


if __name__ == '__main__':
    unittest.main()
