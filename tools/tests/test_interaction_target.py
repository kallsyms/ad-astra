from pathlib import Path
import struct
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from rpcs3_interaction_target import read_target


class Memory:
    def __init__(self):
        self.words = {}
        self.reads = {}
        self.change = None

    def read(self, kind, address):
        assert kind == 'read32'
        self.reads[address] = self.reads.get(address, 0)+1
        if self.change == address and self.reads[address] > 1:
            return self.words[address]+1
        return self.words.get(address, 0)

    def read_many(self, queries):
        return [self.read(*q) for q in queries]


class InteractionTargetTest(unittest.TestCase):
    def fixture(self):
        memory = Memory()
        resource, sensor, table, owner = 0x607d4cb0, 0x60abc000, 0x60200000, 0x2bfb81c1
        entity = table+(owner & 8191)*192
        memory.words.update({resource: 0x80ccaf24, resource+8: 0x808007dd,
            resource+0x104: 0x11f3e042, resource+0x2e4: owner,
            0x01a1d9e8: table, 0x01a1d9ec: 192, entity+12: owner,
            entity+4: 0x94020, entity+0x8c: 0xbf800000, sensor: 0x96268dc5, sensor+4: 0x0400002b,
            sensor+8: 0x80800387, sensor+12: 0x808007d9})
        position = [-249.09141540527344, 5.79852294921875, 6.668774604797363]
        for i, value in enumerate(position):
            memory.words[entity+0x90+4*i] = struct.unpack('>I', struct.pack('>f', value))[0]
        entry = dict(key='96268dc5', variant=4, index=43, resource_address=resource,
                     sensor_address=sensor, auth_schema='808007d9', sense_schema='80800387')
        return memory, entry, entity, position

    def test_position_is_owned_object_not_player_pose(self):
        memory, entry, _, position = self.fixture()
        result = read_target(memory, entry)
        self.assertEqual(result['position'], position)
        self.assertEqual(result['definition'], '80ccaf24')
        self.assertEqual(result['rotation_quaternion'], [0, 0, 0, -1])
        self.assertFalse(result['safe_player_landing'])

    def test_rejects_stale_or_recycled_references(self):
        for mode in ('owner', 'sensor', 'entity_during_read', 'resource_during_read'):
            memory, entry, entity, _ = self.fixture()
            if mode == 'owner': memory.words[entity+12] += 1
            elif mode == 'sensor': memory.words[entry['sensor_address']+4] += 1
            elif mode == 'entity_during_read': memory.change = entity+12
            else: memory.change = entry['resource_address']+0x2e4
            with self.subTest(mode=mode), self.assertRaises(RuntimeError):
                read_target(memory, entry)

    def test_rejects_unknown_layout_and_invalid_position(self):
        for mode in ('schema', 'component', 'stride', 'rotation', 'nan'):
            memory, entry, entity, _ = self.fixture()
            if mode == 'schema': entry['auth_schema'] = 'ffffffff'
            elif mode == 'component': memory.words[entry['resource_address']+8] = 0
            elif mode == 'stride': memory.words[0x01a1d9ec] = 0
            elif mode == 'rotation': memory.words[entity+0x8c] = 0
            else: memory.words[entity+0x90] = 0x7fc00000
            with self.subTest(mode=mode), self.assertRaises(RuntimeError):
                read_target(memory, entry)


if __name__ == '__main__':
    unittest.main()
