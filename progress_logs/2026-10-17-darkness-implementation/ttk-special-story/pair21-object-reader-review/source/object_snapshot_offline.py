"""Offline guard checks; no PINE, SSH, RPCN, or emulator operations."""
import sys
import unittest

sys.path.insert(0, 'tools')
from object_snapshot import capture, object_fields


class Memory:
    def __init__(self):
        self.data = {}
        self.reads = {}
        self.change = None

    def read(self, kind, address):
        self.reads[address] = self.reads.get(address, 0) + 1
        value = self.data.get(address, 0)
        if address == self.change and self.reads[address] > 1:
            value += 1
        return value

    def read_many(self, queries):
        return [self.read(*query) for query in queries]

    def query_string(self, _):
        return 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'

    def status(self):
        return {'status': 'running'}


class SnapshotGuards(unittest.TestCase):
    def fixture(self):
        m = Memory()
        resource, sensor = 0x607d4cb0, 0x60abc000
        entry = dict(key='41d61614', variant=4, index=46,
                     resource_address=resource, sensor_address=sensor, activity=8,
                     resource_handle=0x11f3e042,
                     auth_schema='808007d9', sense_schema='80800387')
        m.data.update({resource: 0x80ccaf24, resource + 8: 0x808007dd,
                       resource + 0x104: 0x11f3e042, resource + 0x110: 2,
                       resource + 0x114: 1, resource + 0x1f0: 1,
                       resource + 0x2e0: 0xffffffff, resource + 0x2e4: 0xffffffff,
                       sensor: 0x41d61614, sensor + 4: 0x0400002e,
                       sensor + 8: 0x80800387, sensor + 12: 0x808007d9,
                       sensor + 0x3c: 8, 0x01a1dec0: 147})
        return m, entry

    def test_absent_entity_retains_applied_generation_witness(self):
        m, e = self.fixture()
        calls = []
        result = capture(m, 101, lambda *a: calls.append(a),
                         lambda _: {'activity_registry': 147, 'sensors': [e]},
                         lambda *a: self.fail('absent entity must not call live-target reader'),
                         lambda *a: self.fail('absent entity cannot acquire component authority'))
        self.assertEqual(result['auth_generation_signed'], 2)
        self.assertEqual(result['sensed_generation_signed'], 1)
        self.assertFalse(result['bound_entity_present'])
        self.assertEqual(len(calls), 2)

    def test_changing_authority_stops_instead_of_retries(self):
        m, e = self.fixture()
        m.change = e['resource_address'] + 0x110
        with self.assertRaises(RuntimeError):
            capture(m, 101, lambda *a: None,
                    lambda _: {'activity_registry': 147, 'sensors': [e]}, None, None)

    def test_changed_schema_or_activity_rejected(self):
        for mode in ('schema', 'identity', 'activity', 'component'):
            m, e = self.fixture()
            if mode == 'schema': e['auth_schema'] = 'ffffffff'
            if mode == 'identity': m.data[e['sensor_address'] + 4] += 1
            if mode == 'activity': m.data[e['sensor_address'] + 0x3c] += 1
            if mode == 'component': m.data[e['resource_address'] + 8] = 0
            with self.subTest(mode=mode), self.assertRaises(RuntimeError):
                object_fields(m, e)

    def test_registry_replacement_rejected(self):
        m, e = self.fixture()
        m.data[0x01a1dec0] = 148
        with self.assertRaises(RuntimeError):
            capture(m, 101, lambda *a: None,
                    lambda _: {'activity_registry': 147, 'sensors': [e]}, None, None)

    def test_resource_replacement_rejected_after_outer_bracket(self):
        m, e = self.fixture()
        calls = []
        def catalog(_):
            calls.append(True)
            row = dict(e)
            if len(calls) > 1:
                row['resource_address'] += 16
            return {'activity_registry': 147, 'sensors': [row]}
        with self.assertRaisesRegex(RuntimeError, 'catalog resource replaced'):
            capture(m, 101, lambda *a: None, catalog, None, None)


if __name__ == '__main__':
    unittest.main()
