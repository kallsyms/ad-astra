"""One-off read-only reader check with explicit native-layout byte fixtures."""

import importlib.util
from pathlib import Path
import json
import struct

HERE = Path(__file__).parent
spec = importlib.util.spec_from_file_location('mode3_reader', HERE / 'P01-read-waypoint-mode3-005.py')
reader = importlib.util.module_from_spec(spec)
spec.loader.exec_module(reader)


class Memory:
    def __init__(self):
        self.bytes = {}

    def put(self, address, value, size=4):
        for offset, byte in enumerate(value.to_bytes(size, 'big')):
            self.bytes[address + offset] = byte

    def read(self, operation, address):
        size = int(operation[4:]) // 8
        return int.from_bytes(bytes(self.bytes.get(address + i, 0) for i in range(size)), 'big')


def fixture(map_value=2):
    memory = Memory()
    objective, target, sensor, target_sensor = 0x400000, 0x420000, 0x500000, 0x520000
    waypoint, manager, style, output, context = objective + 0x150, 0x600000, 0x700000, 0x800000, 0x900000
    entry = manager + 0x10
    for address, value in [(objective, 0x80D5E2B8), (objective + 4, 0x464), (objective + 8, 0x80802993),
                           (objective + 0x104, 11), (target, 0x80D5E3BC), (target + 4, 0x488),
                           (target + 8, 0x808007DD), (target + 0x104, 12), (waypoint + 0xC, map_value),
                           (waypoint + 0x20, 0x25211ADD), (0x01A1DC80, context), (context + 0x110C, 8),
                           (0x01ADAB1C, manager), (manager, 1), (entry + 4, 11), (entry + 8, 0x150),
                           (entry + 0x10, int(map_value == 2)), (0x01ADAB18, style),
                           (0x01ACBDF4, output), (output + 0x900, int(map_value == 2)),
                           (manager + 0x2190, 11 if map_value == 2 else 0),
                           (manager + 0x2194, 0x150 if map_value == 2 else 0)]:
        memory.put(address, value)
    memory.put(objective + 0x110, 3, 1)
    memory.put(waypoint, 8, 1)
    memory.put(waypoint + 1, 3, 1)
    memory.put(waypoint + 0x24, 4, 1)
    memory.put(waypoint + 0x26, 41, 2)
    for address in (objective + 0x114, waypoint + 4):
        memory.put(address, 0x811C9DC5)
        memory.put(address + 4, 255, 1)
        memory.put(address + 6, 65535, 2)
    for index, value in enumerate((-297.29290771484375, -359.6213073730469, -0.5)):
        memory.put(waypoint + 0x10 + index * 4, int.from_bytes(struct.pack('>f', value), 'big'))
    memory.put(entry + 0x425, int(map_value == 1), 1)
    catalog = {'sensors': [dict(key='25211add', variant=32, index=0, auth_schema='80802a1b',
                                initial_pending=False, resource_address=objective, sensor_address=sensor),
                           dict(key='25211add', variant=4, index=41, auth_schema='808007d9',
                                initial_pending=False, resource_address=target, sensor_address=target_sensor)]}
    # The same positive component handle resolves the runtime resource here;
    # sensor-handle references are a separate explicit mapping, as in the helper.
    handles = {11: sensor, 12: target_sensor, 13: objective}
    memory.put(entry + 4, 13)
    memory.put(manager + 0x2190, 13 if map_value == 2 else 0)
    return memory, catalog, lambda client, handle: handles[handle]


def run():
    passed = []
    for map_value in (2, 1):
        memory, catalog, resolve = fixture(map_value)
        result = reader.snapshot(memory, catalog, resolve, map_value)
        reader.require_marker_polarity(result, map_value == 2)
        passed.append('positive-map' + str(map_value))
    cases = {
        'wrong-mode': lambda m, c: m.put(0x400151, 0, 1),
        'wrong-source': lambda m, c: m.put(0x400000, 0x80CC3A29),
        'wrong-target': lambda m, c: m.put(0x400170, 0x1200A031),
        'wrong-current': lambda m, c: m.put(0x90110C, 16),
        'wrong-parent-source': lambda m, c: m.put(0x400114, 0x25211ADD),
        'manager-overflow': lambda m, c: m.put(0x600000, 9),
        'candidate-overflow': lambda m, c: m.put(0x600020, 9),
        'ui-overflow': lambda m, c: m.put(0x800900, 9),
        'target-header': lambda m, c: m.put(0x420008, 0x80800000),
        'sensor-link': lambda m, c: c['sensors'][0].update(sensor_address=0x500004),
    }
    for name, mutate in cases.items():
        memory, catalog, resolve = fixture()
        mutate(memory, catalog)
        try:
            reader.snapshot(memory, catalog, resolve, 2)
        except (ValueError, KeyError):
            passed.append('refused-' + name)
        else:
            raise AssertionError('unsafe native fixture accepted: ' + name)
    memory, catalog, resolve = fixture()
    try:
        reader.snapshot(memory, catalog, resolve, 3)
    except ValueError:
        passed.append('refused-unsupported-map')
    else:
        raise AssertionError('unsupported map accepted')
    result = reader.snapshot(memory, catalog, resolve, 2)
    result['this_registration_selected'] = False
    try:
        reader.require_marker_polarity(result, True)
    except ValueError:
        passed.append('refused-unselected-positive')
    else:
        raise AssertionError('unselected output accepted as owned marker')
    print(json.dumps(dict(status='passed', checks=passed,
                         limits='Byte-layout fixtures only; live ownership and originals remain mandatory.')))


if __name__ == '__main__':
    run()
