"""Finite retirement, applicability and identity controls for route071."""
import struct
import unittest

import read_pilot577 as route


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


