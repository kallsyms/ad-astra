#!/usr/bin/env python3
"""Finite real-reader controls for the pre-Results read-only barrier."""
import copy
import importlib.util
import json
from pathlib import Path

HERE = Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location('model1795', HERE/'P05-crota-model1795.py')
reader = importlib.util.module_from_spec(spec)
spec.loader.exec_module(reader)


class Memory:
    def __init__(self):
        self.values = {}
        self.late = None
        self.reads = 0

    def read(self, name, address):
        self.reads += 1
        value = self.values[address]
        if self.late is not None:
            value = self.late(self, name, address, value)
        return value

    def read_many(self, requests):
        return [self.read(*request) for request in requests]

    def resource(self, handle, base):
        signed = handle if handle < 0x80000000 else handle-0x100000000
        shifted = signed >> 13
        bank = shifted & (((shifted & 0xffffffff) >> 18) | 0x3ff)
        table = 0x200000+bank*64
        # Each selected bank has one handle in this finite memory fixture.
        stride = 0x1000
        data = base-(handle & 0x1fff)*stride
        self.values.update({table+0x10: data, table+0x30: stride, table+0x34: 0,
                            base+8: 0, base+0x14: handle})


def fixture():
    mem = Memory()
    mem.values.update({0x01896d50: 0x180000, 0x180000: 0x200000,
                       0x01abc8ac: 0x300000, 0x300090: 32})
    sensors = []
    for family, index, schema, handle, sensor_handle, base, sensor in [
        (15, 0, '808008d0', 0x2001, 0x4001, 0x61000000, 0x62000000),
        (16, 3, '808008a3', 0x6001, 0x8001, 0x63000000, 0x64000000),
    ]:
        mem.resource(handle, base)
        mem.resource(sensor_handle, sensor)
        mem.values[base+0x104] = sensor_handle
        for i, value in enumerate([int(reader.KEY, 16), family << 24 | index, 0xffffffff, int(schema, 16)]):
            mem.values[sensor+4*i] = value
        mem.values[sensor+0x15] = 0
        sensors.append(dict(key=reader.KEY, variant=family, index=index, auth_schema=schema,
            sense_schema=None, initial_pending=False, resource_handle=handle,
            resource_address=base, sensor_address=sensor))
    board, life, definition = 0x61000000, 0x63000000, 0x50000000
    mem.resource(0x80aae242, definition)
    authority = board+0x110
    mem.values.update({life+0x108: 3, authority: 1, authority+0x10: reader.CHARACTER >> 32,
        authority+0x14: reader.CHARACTER & 0xffffffff, authority+0x1c: 23,
        board+0x4580: 0x80aae242, authority+0x445c: 0x811c9dc5,
        definition+0x28: 15, definition+0x2c: 0x100, board+0x4584: 0})
    descriptor = definition+0x100+0x3c+20
    mem.values.update({descriptor: 0x232708fc, descriptor+12: 0, descriptor+13: 0})
    for index in range(23):
        mem.values[authority+0x20+4*index] = 0x41000000 if index == 1 else 0
    model = 0x40000000+0xc58
    mem.values.update({reader.MODEL_ROOT: 0x40000000, model: 1,
        model+0x58: reader.CHARACTER >> 32, model+0x5c: reader.CHARACTER & 0xffffffff,
        model+0xd4: 1, model+0xd8: 0x41000000})
    qualified = reader.prepare(mem, dict(sensors=sensors), 32)
    return mem, qualified, board, life, model, descriptor


def main():
    outputs = []
    for name in ['ready', 'stale-cache', 'dirty', 'startup', 'model-empty', 'foreign-character',
                 'generation', 'wrong-label', 'wrong-config', 'late-root', 'late-current']:
        mem, qualified, board, life, model, descriptor = fixture()
        if name == 'stale-cache':
            mem.values[model+0xd8] = 0
        elif name == 'dirty':
            mem.values[board+0x4584] = 1
        elif name == 'startup':
            mem.values[life+0x108] = 1
        elif name == 'model-empty':
            mem.values[model] = 0
        elif name == 'foreign-character':
            mem.values[model+0x5c] += 1
        elif name == 'generation':
            mem.values[board+0x14] += 0x10000
        elif name == 'wrong-label':
            mem.values[descriptor] = 0x3ae1f134
        elif name == 'wrong-config':
            mem.values[board+0x456c] = 1
        elif name in ('late-root', 'late-current'):
            target = reader.MODEL_ROOT if name == 'late-root' else 0x300090
            seen = [0]
            def drift(memory, operation, address, value):
                if address == target:
                    seen[0] += 1
                    if seen[0] > 1:
                        return value+4
                return value
            mem.late = drift
        try:
            result = reader.snapshot(mem, copy.deepcopy(qualified))
            status = 'ready' if result['ready'] else 'wait'
            detail = result
        except reader.PendingModel as error:
            status, detail = 'wait', str(error)
        except ValueError as error:
            status, detail = 'refused', str(error)
        expected = 'ready' if name == 'ready' else 'wait' if name in ('stale-cache', 'dirty', 'startup', 'model-empty') else 'refused'
        assert status == expected, (name, status, expected, detail)
        outputs.append(dict(name=name, status=status, expected=expected, detail=detail,
                            memory_writes=0, results_requests=0))
    print(json.dumps(dict(id='P05-crota-model-controls1795', controls=outputs), indent=2))


if __name__ == '__main__':
    main()
