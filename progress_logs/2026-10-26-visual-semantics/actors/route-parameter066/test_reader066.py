"""Finite source-domain and full-generation controls for reader066."""
import struct
import unittest
import read_route066 as route


class Client:
    def __init__(self):
        self.memory = {}

    def put(self, address, *values):
        for i, value in enumerate(values):
            self.memory[address + 4 * i] = value

    def read(self, kind, address):
        if kind != 'read32':
            raise AssertionError(kind)
        return self.memory[address]

    def read_many(self, requests):
        return [self.read(*request) for request in requests]


def resource_fixture(client, handle, address):
    client.put(0x01896D50, 0x1900000)
    client.put(0x1900000, 0x2000000)
    signed = handle if handle < 0x80000000 else handle - 0x100000000
    shifted = (signed >> 13) & 0xFFFFFFFF
    bank = shifted & ((shifted >> 18) | 0x3FF)
    row = 0x2000000 + 64 * bank
    data, stride = address - (handle & 8191) * 0x100, 0x100
    client.put(row + 0x10, data)
    client.put(row + 0x30, stride, 0)
    client.put(address + 8, 0)


class Controls(unittest.TestCase):
    def test_installed_signed_bank_is_separate_from_runtime_domain(self):
        client = Client()
        resource_fixture(client, 0x80D00374, 0x72003000)
        self.assertEqual(route.resource(client, 0x80D00374, installed=True), 0x72003000)
        with self.assertRaisesRegex(RuntimeError, 'domain'):
            route.resource(client, 0x80D00374)

    def test_exact_two_value_table_and_source_handle(self):
        client = Client()
        resource_fixture(client, 0x80D00374, 0x72003000)
        client.put(0x61000000, 0x80D00374, 0x148)
        tail = 0x72003000 + 0x148 + 0x44
        client.put(tail + 0x20, 2, 0x30)
        client.put(tail + 0x64, 0, 0x40800000)
        slot = lambda index: ([0x123, 0, 0], 0x61000000)
        self.assertEqual(route.route_table(route.Read(client), slot)['parameter_words'], [0, 0x40800000])
        client.put(tail + 0x20, 1)
        with self.assertRaisesRegex(RuntimeError, 'two installed'):
            route.route_table(route.Read(client), slot)
        client.put(0x61000000, 0x80D00373)
        with self.assertRaisesRegex(RuntimeError, 'binding'):
            route.route_table(route.Read(client), slot)

    def test_parent_chain_rejects_recycled_full_generation(self):
        client = Client()
        client.put(0x01A1D9E8, 0x62000000, 0xC0)
        owner, parent = 0x12340001, 0x34560002
        for handle, next_handle in ((owner, parent), (parent, 0xFFFFFFFF)):
            address = 0x62000000 + (handle & 8191) * 0xC0
            client.put(address + 0xC, handle)
            client.put(address + 0x2C, next_handle)
        values = struct.unpack('>8I', struct.pack('>8f', 0, 0, 0, 1, 499, -461, 15, 1))
        client.put(0x62000000 + 2 * 0xC0 + 0x80, *values)
        self.assertEqual(route.entity_root(route.Read(client), owner)['owner'], parent)
        client.put(0x62000000 + 2 * 0xC0 + 0xC, parent + 0x2000)
        with self.assertRaisesRegex(RuntimeError, 'generation'):
            route.entity_root(route.Read(client), owner)

    def test_late_identity_mutation_refuses_but_pose_is_observational(self):
        client = Client()
        client.put(0x61000000, 0x12340001, 100)
        read = route.Read(client)
        read.words(0x61000000, 1)
        read.words(0x61000004, 1, identity=False)
        client.put(0x61000004, 101)
        read.recheck()
        client.put(0x61000000, 0x12342001)
        with self.assertRaisesRegex(RuntimeError, 'identity/source'):
            read.recheck()


if __name__ == '__main__':
    unittest.main()
