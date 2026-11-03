#!/usr/bin/env python3
"""Bounded layout/refusal checks using literal source-qualified cache offsets."""
import importlib.util
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parent.parent / 'actors'))
spec = importlib.util.spec_from_file_location('targets', HERE / 'read_crota_holder_targets.py')
targets = importlib.util.module_from_spec(spec)
spec.loader.exec_module(targets)
ADDRESS = 0x60001000
SENSOR = 0x60002000


class Client:
    def __init__(self, outer, inner):
        self.memory = {ADDRESS: 0, ADDRESS + 4: 0x180, ADDRESS + 8: 0,
                       ADDRESS + 0x17c: 0}
        for index, word in enumerate([0xf72adf7f, 0x18000036, 0x8080048a, 0x8080065c]):
            self.memory[SENSOR + 4 * index] = word
        for offset in range(0, 0x60, 4):
            self.memory[ADDRESS + 0x110 + offset] = 0
        self.memory[ADDRESS + 0x118] = 0x811c9dc5
        self.memory[ADDRESS + 0x11c] = 0xff00ffff
        self.memory[ADDRESS + 0x120] = outer
        self.memory[ADDRESS + 0x130] = inner

    def read(self, kind, address):
        return self.memory[address]

    def read_many(self, operations):
        return [self.read(kind, address) for kind, address in operations]


survey = dict(registry_address=0x60003000, sensors=[dict(
    key='f72adf7f', variant=24, index=54, auth_schema='8080065c', sense_schema='8080048a',
    resource_address=ADDRESS, sensor_address=SENSOR, resource_handle=0x12345678)])
targets.volume.source_pair = lambda *args: dict(pair=[0x12345678, 0], receiver=ADDRESS)
for outer, inner, mode in [(0xffffffff, 0xffffffff, 'absent'),
                           (0x80800c8f, 0x80800e32, 'all_players'),
                           (0xffffffff, 0x80800e32, 'absent'),
                           (0x80800c8f, 0xffffffff, 'pending')]:
    client = Client(outer, inner)
    value = targets.read_holder(client, survey)
    assert value['reference'] == targets.NULL and value['targets_mode'] == mode
    assert value['pending'] == (mode == 'pending')
for outer, inner in [(0x80800c8e, 0x80800e32), (0x80800c8f, 0x80800e31)]:
    try:
        targets.read_holder(Client(outer, inner), survey)
    except RuntimeError:
        pass
    else:
        raise AssertionError('unlisted selected union accepted')
client = Client(0xffffffff, 0xffffffff)
client.memory[ADDRESS + 4] = 0x17c
try:
    targets.read_holder(client, survey)
except RuntimeError:
    pass
else:
    raise AssertionError('unbounded dirty-byte read accepted')
print('passed: four active/inactive/pending layouts, two wrong selectors, extent refusal')
