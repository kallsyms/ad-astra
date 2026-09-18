from pathlib import Path
import struct
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from rpcs3_squad_targets import read_squad
from test_interaction_target import Memory


class SquadTargetsTest(unittest.TestCase):
    def fixture(self):
        m = Memory()
        resource, sensor = 0x607d0100, 0x60abc000
        actors, entities, handle, owner = 0x609db880, 0x602ae300, 0x4cf5800c, 0x51fb8028
        actor, entity = actors+(handle & 8191)*0x28e0, entities+(owner & 8191)*0xc0
        def put(address, values):
            m.words.update({address+4*i: value for i, value in enumerate(values)})
        put(resource, [0x80cb92e3, 0x3e4, 0x808005a7])
        put(resource+0x104, [0x11223344])
        put(resource+0x1d8, [1, 0x89077499, handle])
        put(sensor, [0x4c63792c, 0x01000018, 0x80800357, 0x8080071e])
        put(sensor+0x3c, [19])
        put(0x01a1e168, [actors, 0x28e0])
        put(0x01a1d9e8, [entities, 0xc0])
        put(actor+0x24, [0x43fa2113, 0xabcdef, handle, owner])
        put(entity+12, [owner])
        position = [47.90019607543945, -119.0911865234375, 5.231559753417969]
        put(entity+0x90, struct.unpack('>3I', struct.pack('>3f', *position)))
        entry = dict(key='4c63792c', variant=1, index=24, activity=19,
                     resource_address=resource, sensor_address=sensor, resource_handle=0x43fa2113,
                     sense_schema='80800357', auth_schema='8080071e')
        return m, entry, actor, entity, position

    def test_observed_join_without_alive_or_safe_landing_claim(self):
        m, entry, _, _, position = self.fixture()
        result = read_squad(m, entry)
        self.assertEqual(result['targets'][0]['position'], position)
        self.assertEqual(result['targets'][0]['owner'], 0x51fb8028)
        self.assertIsNone(result['targets'][0]['alive'])
        self.assertFalse(result['safe_player_landing'])
        self.assertFalse(result['alive_status_known'])

    def test_stale_identity_layout_and_nonfinite_fail_closed(self):
        for mode in ('actor', 'squad', 'owner', 'sensor', 'count', 'stride', 'schema', 'nan'):
            m, e, actor, entity, _ = self.fixture()
            address = {'actor': actor+0x2c, 'squad': actor+0x24, 'owner': entity+12,
                       'sensor': e['sensor_address'], 'count': e['resource_address']+0x1d8,
                       'stride': 0x01a1e16c, 'schema': e['resource_address']+8, 'nan': entity+0x90}[mode]
            m.words[address] = 33 if mode == 'count' else 0x7fc00000 if mode == 'nan' else 0
            with self.subTest(mode=mode), self.assertRaises(RuntimeError):
                read_squad(m, e)

    def test_identity_and_membership_races_fail_closed(self):
        for name in ('actor', 'owner', 'members', 'activity', 'table'):
            m, e, actor, entity, _ = self.fixture()
            m.change = {'actor': actor+0x2c, 'owner': entity+12,
                        'members': e['resource_address']+0x1e0,
                        'activity': e['sensor_address']+0x3c, 'table': 0x01a1e168}[name]
            with self.subTest(name=name), self.assertRaises(RuntimeError):
                read_squad(m, e)

    def test_absent_actor_or_entity_reported_without_position(self):
        for name in ('actor', 'entity'):
            m, e, actor, _, _ = self.fixture()
            m.words[e['resource_address']+0x1e0 if name == 'actor' else actor+0x30] = 0xffffffff
            result = read_squad(m, e)
            self.assertEqual(result['targets'], [])
            self.assertEqual(len(result['unresolved']), 1)


if __name__ == '__main__':
    unittest.main()
