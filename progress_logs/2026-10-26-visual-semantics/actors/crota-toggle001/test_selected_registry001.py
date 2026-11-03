import unittest
from selected_registry001 import SelectedRegistry, BASE, INDEX


class Memory:
    def __init__(self):
        self.values = {}

    def put(self, address, values):
        for index, value in enumerate(values):
            self.values[address + 4*index] = value

    def read(self, operation, address):
        return self.values[address]

    def read_many(self, commands):
        return [self.read(*command) for command in commands]


def fixture():
    memory = Memory()
    memory.values[INDEX] = 3
    memory.put(BASE, [0x100, 0, 0x100])
    pointer = BASE + 0x100 + 3*0x100 + 0x30
    memory.values[pointer] = registry = 0x60000000
    memory.values[registry + 4] = 1
    memory.put(registry + 8, [16, 4, 0xCBF226C5])
    slot = registry + 0x510 + 28*(4 + 10)
    memory.put(slot, [0x4001, 0, 0])
    memory.values[0x01896D50] = 0x10000
    memory.values[0x10000] = 0x20000
    for family, data in ((2,0x60010000),(3,0x60020000)):
        table = 0x20000 + 64*family
        memory.values[table + 0x10] = data
        memory.put(table + 0x30, [256, 0])
    resource, sensor_address = 0x60010100, 0x60020200
    memory.values[resource + 8] = 0
    memory.values[sensor_address + 8] = 0
    memory.values[resource + 0x104] = 0x6002
    sensor = dict(key='cbf226c5', index=10, resource_handle=0x4001,
                  resource_address=resource, sensor_address=sensor_address)
    return memory, sensor, pointer, registry, slot


class SelectedRegistryCases(unittest.TestCase):
    def test_native_key_span_slot_and_both_resource_handles_match(self):
        memory, sensor, *_ = fixture()
        guard = SelectedRegistry(memory, sensor)
        guard.check()

    def test_changed_registry_key_span_or_full_handle_refuses(self):
        for kind in ('index','registry','key','span','handle','sensor'):
            with self.subTest(kind=kind):
                memory,sensor,pointer,registry,slot = fixture()
                guard = SelectedRegistry(memory,sensor)
                address = dict(index=INDEX, registry=pointer, key=registry+16,
                               span=registry+12, handle=slot,
                               sensor=sensor['resource_address']+0x104)[kind]
                memory.values[address] += 1
                with self.assertRaises((RuntimeError,KeyError)):
                    guard.check()

    def test_an_unregistered_still_readable_old_resource_is_not_adopted(self):
        memory,sensor,_,_,slot = fixture()
        guard = SelectedRegistry(memory,sensor)
        memory.values[slot] = 0x4002
        with self.assertRaisesRegex(RuntimeError,'lifetime'):
            guard.check()


if __name__ == '__main__':
    unittest.main()
