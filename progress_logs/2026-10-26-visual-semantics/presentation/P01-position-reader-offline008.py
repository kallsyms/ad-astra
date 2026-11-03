"""One-off Position snapshot tests using exact-layout byte fixtures."""

import importlib.util
import json
from pathlib import Path

HERE = Path(__file__).parent


def load(name, filename):
    spec = importlib.util.spec_from_file_location(name, HERE / filename)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


reader = load('position', 'P01-read-waypoint-position008.py')


class Memory:
    def __init__(self):
        self.data = {}

    def put(self, address, value, size=4):
        for offset, byte in enumerate(value.to_bytes(size, 'big')):
            self.data[address + offset] = byte

    def read(self, operation, address):
        size = int(operation[4:]) // 8
        return int.from_bytes(bytes(self.data.get(address + i, 0) for i in range(size)), 'big')


def fixture(target='alias', treatment=False):
    import struct
    memory = Memory()
    resource, life = 0x400000, 0x420000
    waypoint, manager, style, ui, context = resource + 0x150, 0x600000, 0x700000, 0x800000, 0x900000
    entry = manager + 0x10
    position = [-83.91325378417969, -651.8060913085938, 8.775662422180176]
    if treatment:
        position[0] += 8
    values = [(resource, 0x80CC3A29), (resource + 4, 0x464), (resource + 8, 0x80802993),
              (resource + 0x104, 11), (life + 0x104, 12), (waypoint + 0xC, 7),
              (waypoint + 0x20, 0x1200A031), (0x01A1DC80, context), (context + 0x110C, 56),
              (0x01ADAB1C, manager), (manager, 1), (entry + 4, 13), (entry + 8, 0x150),
              (entry + 0x10, 1), (entry + 0x24, 1), (entry + 0x30, 2),
              (0x01ADAB18, style), (0x01ACBDF4, ui), (ui + 0x900, 1),
              (manager + 0x2190, 13), (manager + 0x2194, 0x150)]
    for address, value in values:
        memory.put(address, value)
    memory.put(resource + 0x110, 3, 1)
    memory.put(life + 0x108, 3, 1)
    memory.put(waypoint, 9, 1)
    memory.put(waypoint + 1, 0, 1)
    memory.put(waypoint + 0x24, 61 if target == 'alias' else 44, 1)
    memory.put(waypoint + 0x26, 46 if target == 'alias' else 42, 2)
    for address in (resource + 0x114, waypoint + 4):
        memory.put(address, 0x811C9DC5)
        memory.put(address + 4, 255, 1)
        memory.put(address + 6, 65535, 2)
    for index, value in enumerate(position):
        bits = int.from_bytes(struct.pack('>f', value), 'big')
        memory.put(waypoint + 0x10 + index * 4, bits)
        memory.put(entry + 0x40 + index * 4, bits)
    memory.put(entry + 0x425, 1, 1)
    catalog = dict(sensors=[dict(key='1200a031', variant=32, index=1, auth_schema='80802a1b', initial_pending=False,
                                resource_address=resource, sensor_address=0x500000),
                            dict(key='4786c0e0', variant=16, index=3, auth_schema='808008a3', initial_pending=False,
                                 resource_address=life, sensor_address=0x520000)])
    handles = {11: 0x500000, 12: 0x520000, 13: resource}
    return memory, catalog, lambda client, handle: handles[handle], position


def main():
    checks = []
    for target, treatment in [('original', False), ('alias', False), ('alias', True)]:
        memory, catalog, resolve, position = fixture(target, treatment)
        result = reader.snapshot(memory, catalog, resolve, target, position)
        assert result['candidate_position'] == position
        checks.append('positive-' + target + ('-B' if treatment else '-A'))
    for name, address, value in [('wrong-target', 0x400174, 44),
                                 ('unselected', 0x602194, 0),
                                 ('extra-registration', 0x600000, 2),
                                 ('entity-identity', 0x600034, 0x22FB8003),
                                 ('candidate-position', 0x600050, 0),
                                 ('wrong-mode', 0x400151, 3)]:
        memory, catalog, resolve, position = fixture()
        memory.put(address, value, 1 if name in {'wrong-target', 'wrong-mode'} else 4)
        try:
            reader.snapshot(memory, catalog, resolve, 'alias', position)
        except ValueError:
            checks.append('refused-' + name)
        else:
            raise AssertionError('incorrect Position predicate accepted: ' + name)
    print(json.dumps(dict(status='passed', checks=checks, no_PINE_or_native_writes=True,
                         limit='Offline bytes only. Live empty alias, fixed owner/camera and original marker frames remain mandatory.')))


if __name__ == '__main__':
    main()
