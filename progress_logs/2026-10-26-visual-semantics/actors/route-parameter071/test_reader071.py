"""Finite retirement, applicability and identity controls for route071."""
import struct
import unittest

import read_route071 as route


class Client:
    def __init__(self):
        self.memory = {}

    def put(self, address, *values):
        for index, value in enumerate(values):
            self.memory[address + index * 4] = value

    def read(self, kind, address):
        if kind == 'read32':
            return self.memory[address]
        word = self.memory[address & ~3]
        if kind == 'read16':
            return (word >> (16 if address % 4 == 0 else 0)) & 0xFFFF
        if kind == 'read8':
            return (word >> (24 - 8 * (address % 4))) & 255
        raise AssertionError(kind)

    def read_many(self, requests):
        return [self.read(*request) for request in requests]


def resource_fixture(client, handle, address):
    client.put(0x01896D50, 0x1900000)
    client.put(0x1900000, 0x2000000)
    signed = handle if handle < 0x80000000 else handle - 0x100000000
    shifted = (signed >> 13) & 0xFFFFFFFF
    bank = shifted & ((shifted >> 18) | 0x3FF)
    row = 0x2000000 + 64 * bank
    client.put(row + 0x10, address - (handle & 8191) * 0x100)
    client.put(row + 0x30, 0x100, 0)
    client.put(address + 8, 0)


def pilot_fixture(mode='present', generation=3, index=0):
    client = Client()
    controller, sensor, context, authority = 0x61001000, 0x6200A000, 0x63000000, 0x64000000
    sensor_handle, context_handle, unit_handle = 0x00940001, 0x00960002, 0x00980003
    for handle, address in ((0x80D0037B, 0x72003000), (sensor_handle, sensor),
                            (context_handle, context), (unit_handle, 0x62700000)):
        resource_fixture(client, handle, address)
    definition = 0x72003000 + 0xA64
    client.put(definition + 0x24, route.KEY, 0x02000006, 18)
    client.put(context + 0x844, 1 << 18)
    client.put(context + 0x850, 0)
    client.put(controller, 0x80D0037B, 0xA64, 0x80800904)
    client.put(controller + 0x104, sensor_handle, generation)
    actor_handle, owner = 0x12340004, 0x24680001
    client.put(controller + 0x174, actor_handle if mode == 'present' else route.ABSENT)
    client.put(controller + 0x14C, 0)
    client.put(controller + 0x190, 0)
    client.put(controller + 0xA08, 0x811C9DC5, 0xFF00FFFF, route.ABSENT)
    client.put(sensor, route.KEY, 0x02000006, 0x808005D9, 0x80800868)
    client.put(sensor + 0x14, 0)
    client.put(sensor + 0x28, 0, 2 << 16)
    client.put(sensor + 0x3C, 18, 0)
    client.put(0x01917100, 0, 0, 64)
    client.put(0x01917100 + 2 * 64 + 0x30, authority)
    client.put(authority, *([0] * (0x60 // 4)))
    client.put(authority, generation, 0x100 if mode == 'present' else 0)
    client.put(authority + 0x50, route.KEY, 0x38000043, index)
    client.put(authority + 0xB8, 0)
    client.put(authority + 0x8C0, 0)
    actors, stride = 0x66000000, 0x28E0
    client.put(0x01A1E168, actors, stride)
    actor = actors + (actor_handle & 8191) * stride
    client.put(actor + 0x2C, actor_handle, owner)
    entity_table = 0x64800000
    client.put(0x01A1D9E8, entity_table, 0xC0)
    entity = entity_table + (owner & 8191) * 0xC0
    client.put(entity + 0xC, owner)
    client.put(entity + 0x2C, route.ABSENT)
    client.put(entity + 0x3C, unit_handle)
    pose = struct.unpack('>8I', struct.pack('>8f', 0, 0, 0, 1, 499, -461, 15, 1))
    client.put(entity + 0x80, *pose)
    client.put(0x62700000 + 4, 0x80D0BF36)
    client.put(0x62700000 + 0x3C, owner)
    registry = dict(context=context, context_handle=context_handle)
    slot = lambda number: ([0xABCD, 0, 0], controller)
    return client, registry, slot


class Controls(unittest.TestCase):
    def test_matching_present_and_absent_lifetimes(self):
        for mode, generation, index in (('present', 3, 0), ('absent', 4, 0), ('present', 5, 1)):
            client, registry, slot = pilot_fixture(mode, generation, index)
            value = route.pilot(route.Read(client), slot, registry, index, generation, mode)
            self.assertEqual(value['mode'], mode)
            self.assertEqual(value['generation'], generation)
            self.assertTrue(value['applicability']['qualified'])
            self.assertEqual('root' in value, mode == 'present')

    def test_absence_and_generation_are_required_before_creation(self):
        client, registry, slot = pilot_fixture()
        with self.assertRaisesRegex(RuntimeError, 'Enabled'):
            route.pilot(route.Read(client), slot, registry, 0, 3, 'absent')
        with self.assertRaisesRegex(RuntimeError, 'generation'):
            route.pilot(route.Read(client), slot, registry, 0, 2, 'present')
        client, registry, slot = pilot_fixture('absent', 4)
        client.put(slot(6)[1] + 0x174, 0x12340004)
        with self.assertRaisesRegex(RuntimeError, 'removed'):
            route.pilot(route.Read(client), slot, registry, 0, 4, 'absent')

    def test_applicability_requires_active_and_unblocked_exact_map(self):
        for active, blocked in ((0, 0), (1 << 18, 1 << 18), (1 << 17, 0)):
            client, registry, slot = pilot_fixture()
            client.put(registry['context'] + 0x844, active)
            client.put(registry['context'] + 0x850, blocked)
            with self.assertRaisesRegex(RuntimeError, 'applicability'):
                route.pilot(route.Read(client), slot, registry, 0, 3, 'present')

    def test_authored_reference_map_and_definition_header_are_exact(self):
        for offset, value, message in ((0x24, route.KEY + 1, 'reference'),
                                       (0x2C, 17, 'map'), (0x28, 0x02000007, 'reference')):
            client, registry, slot = pilot_fixture()
            client.put(0x72003000 + 0xA64 + offset, value)
            with self.assertRaisesRegex(RuntimeError, message):
                route.pilot(route.Read(client), slot, registry, 0, 3, 'present')
        client, registry, slot = pilot_fixture()
        client.put(slot(6)[1] + 8, 0x80800810)
        with self.assertRaisesRegex(RuntimeError, 'schema'):
            route.pilot(route.Read(client), slot, registry, 0, 3, 'present')

    def test_pending_route_is_observed_then_refused_until_settled(self):
        client, registry, slot = pilot_fixture()
        client.put(slot(6)[1] + 0xA08, route.KEY, 0x38000043, 0)
        with self.assertRaisesRegex(RuntimeError, 'still pending'):
            route.pilot(route.Read(client), slot, registry, 0, 3, 'present')

    def test_foreign_full_handle_and_late_generation_refuse(self):
        client, registry, slot = pilot_fixture()
        actor = 0x66000000 + 4 * 0x28E0
        client.put(actor + 0x2C, 0x12342004)
        with self.assertRaisesRegex(RuntimeError, 'generation'):
            route.pilot(route.Read(client), slot, registry, 0, 3, 'present')
        client, registry, slot = pilot_fixture()
        read = route.Read(client)
        route.pilot(read, slot, registry, 0, 3, 'present')
        client.put(actor + 0x2C, 0x12342004)
        with self.assertRaisesRegex(RuntimeError, 'identity/source'):
            read.recheck()

    def test_selected_registry_uses_its_own_full_context_reference(self):
        client = Client()
        client.put(0x01A1DEC0, 1 << 16)
        client.put(0x01917100, 0, 0, 64)
        registry = 0x61000000
        client.put(0x01917100 + 64 + 0x30, registry)
        client.put(registry + 4, 1)
        handle = 0x00960002
        resource_fixture(client, handle, 0x63000000)
        client.put(registry + 8, 100, 0, route.KEY, handle)
        value, _ = route.selected_registry(route.Read(client))
        self.assertEqual(value['context_handle'], handle)
        self.assertEqual(value['context'], 0x63000000)
        read = route.Read(client)
        route.selected_registry(read)
        client.put(registry + 0x14, handle + 0x2000)
        with self.assertRaisesRegex(RuntimeError, 'identity/source'):
            read.recheck()

    def test_installed_domain_is_not_a_runtime_allocation(self):
        client = Client()
        resource_fixture(client, 0x80D00374, 0x72003000)
        self.assertEqual(route.resource(client, 0x80D00374, installed=True), 0x72003000)
        with self.assertRaisesRegex(RuntimeError, 'domain'):
            route.resource(client, 0x80D00374)

    def test_index_and_command_vectors_are_checked_separately(self):
        client, registry, slot = pilot_fixture(index=1)
        with self.assertRaisesRegex(RuntimeError, 'ParameterIndex'):
            route.pilot(route.Read(client), slot, registry, 0, 3, 'present')
        client.put(0x64000000 + 0xB8, 1)
        with self.assertRaisesRegex(RuntimeError, 'nonempty'):
            route.pilot(route.Read(client), slot, registry, 1, 3, 'present')


if __name__ == '__main__':
    unittest.main()
