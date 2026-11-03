#!/usr/bin/env python3
"""Finite real-reader controls for the pre-Results read-only barrier."""
import copy
import importlib.util
import json
from pathlib import Path

HERE = Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location('model1822', HERE/'P05-crota-model1822.py')
reader = importlib.util.module_from_spec(spec)
spec.loader.exec_module(reader)


class Memory:
    def __init__(self):
        self.values = {}
        self.tables = 0x200000
        self.loaded = None
        self.late = None
        self.reads = 0

    def read(self, name, address):
        self.reads += 1
        if name == 'read8' and address not in self.values:
            value = (self.values[address & ~3] >> (24-8*(address & 3))) & 255
        else:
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
        table = self.tables+bank*64
        # Each selected bank has one handle in this finite memory fixture.
        stride = 0x1000
        data = base-(handle & 0x1fff)*stride
        self.values.update({table+0x10: data, table+0x30: stride, table+0x34: 0,
                            base+8: 0, base+0x14: handle})


def fixture():
    mem = Memory()
    headers = json.loads((HERE/'P05-crota-headers1820.json').read_text())['rows']
    lookups = json.loads(json.loads((HERE/'P05-crota-lookups1821.json').read_text())['stdout'])['lookups']
    # Preserve the actual two native pool layouts and original header words.
    # Only authority/cache values below are a disclosed synthetic positive.
    mem.tables = lookups[0]['tables']
    mem.values[0x01896d50] = lookups[0]['root']
    mem.values[lookups[0]['root']] = mem.tables
    for row in lookups:
        for i, value in enumerate(row['table_words']):
            mem.values[row['table']+4*i] = value
        for i, value in enumerate(row['slot_words']):
            mem.values[row['slot']+4*i] = value
    sensors = []
    for row in headers.values():
        for address, values in [(row['base'], row['resource_words']), (row['resolved_sensor'], row['sensor_words'])]:
            for i, value in enumerate(values):
                mem.values[address+4*i] = value
        mem.values[row['entry']['resource_address']+0x104] = row['sensor_handle']
        sensors.append(copy.deepcopy(row['entry']))
    mem.loaded = dict(sensors=sensors, activity_registry=21, registry_address=0x30050000)
    mem.values.update({0x01abc8ac: 0x300000, 0x300090: 32})
    board, life = [headers[str(family)]['entry']['resource_address'] for family in (15, 16)]
    definition = 0x50000000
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
    qualified = reader.prepare(mem, mem.loaded, 32)
    return mem, qualified, board, life, model, descriptor


def main():
    outputs = []
    for name in ['ready', 'actual-header-sentinels', 'stale-cache', 'dirty', 'startup', 'model-empty', 'foreign-character',
                 'generation', 'sensor-generation', 'wrong-label', 'wrong-config', 'late-root', 'late-current']:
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
            mem.loaded['sensors'][0]['resource_handle'] ^= 0x800000
        elif name == 'sensor-generation':
            mem.values[board+0x104] ^= 0x800000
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
            result = reader.snapshot(mem, copy.deepcopy(qualified), catalog_fn=lambda client: copy.deepcopy(client.loaded))
            status = 'ready' if result['ready'] else 'wait'
            detail = result
        except reader.PendingModel as error:
            status, detail = 'wait', str(error)
        except ValueError as error:
            status, detail = 'refused', str(error)
        expected = 'ready' if name in ('ready', 'actual-header-sentinels') else 'wait' if name in ('stale-cache', 'dirty', 'startup', 'model-empty') else 'refused'
        assert status == expected, (name, status, expected, detail)
        outputs.append(dict(name=name, status=status, expected=expected, detail=detail,
                            memory_writes=0, results_requests=0))
    # The exact old reader must fail on these retained native headers; this
    # catches the concrete mistaken class-layout assumption before the fix.
    old_spec = importlib.util.spec_from_file_location('old1795', HERE/'P05-crota-model1795.py')
    old = importlib.util.module_from_spec(old_spec)
    old_spec.loader.exec_module(old)
    mem, qualified, *_ = fixture()
    try:
        old.snapshot(mem, qualified)
        raise AssertionError('old header assertion unexpectedly accepted actual shape')
    except ValueError as error:
        assert str(error) == 'controller full generation or registration changed'
        failed_before = str(error)
    print(json.dumps(dict(id='P05-crota-model-controls1822', controls=outputs,
        failing_before_actual_header=failed_before,
        fixture_scope='Actual1820 controller/sensor headers and1821 bank/slot words; authority/cache8 is synthetic, no game effect.'), indent=2))


if __name__ == '__main__':
    main()
