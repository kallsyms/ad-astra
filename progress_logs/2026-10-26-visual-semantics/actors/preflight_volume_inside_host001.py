#!/usr/bin/env python3
"""Rehearse the actual Inside writer JSON and bounded native-application path."""
import copy
import hashlib
import json
from pathlib import Path
import sys

import preflight_crota_volume_source001 as metadata
import read_crota_volume_inside as reader
import run_crota_volume_inside as host

BASE = Path(__file__).parent


def host_case(mode='success'):
    rows = json.loads((BASE / 'volume-inside-actual-api-json001.json').read_text())['rows']
    results = [copy.deepcopy(row['result']) for row in rows]
    captured = copy.deepcopy(results[0])
    captured['baseline'] = copy.deepcopy(results[0]['before'])
    state = dict(index=0, requests=[], measures=[], cleanup=None, qualified=False)
    session = captured['session_id']

    def request(label, action, inside=None):
        state['requests'].append((label, action, inside))
        if action == 'capture':
            assert state['qualified']
            return captured
        if mode == 'uncertain-B' and label == 'B-true':
            raise RuntimeError('actual transport outcome unknown')
        result = copy.deepcopy(results[state['index']])
        state['index'] += 1
        if mode == 'foreign-session' and label == 'A-false-control':
            result['session_id'] = 'foreign'
        return result

    def guard(inside, measured):
        if mode == 'owner-change' and inside is True and measured:
            raise RuntimeError('changed owner, actual tuple already retained')

    def qualify():
        state['qualified'] = True

    try:
        host.execute(session, request, guard,
                     lambda label, inside, measured: state['measures'].append((label, inside, measured)),
                     lambda *args: None, qualify, lambda value: state.update(cleanup=value))
    except RuntimeError:
        if mode == 'success':
            raise
    else:
        assert mode == 'success'
    if mode == 'success':
        assert [(action, inside) for _, action, inside in state['requests']] == [
            ('capture', None), ('publish', False), ('publish', True), ('publish', False), ('restore', None)]
        assert state['cleanup']['native_original_ready'] and state['cleanup']['wrote']
    elif mode == 'uncertain-B':
        assert state['cleanup']['publication_uncertain'] and not state['cleanup']['wrote']
        assert sum(label == 'B-true' for label, _, _ in state['requests']) == 1
        assert all(label != 'C-false-restored' for label, _, _ in state['requests'])
    else:
        assert all(label != 'C-false-restored' for label, _, _ in state['requests'])
    return dict(case=mode, requests=state['requests'], measured=state['measures'], cleanup=state['cleanup'])


class Memory(metadata.Memory):
    def read(self, operation, address):
        if operation == 'read32':
            return super().read(operation, address)
        shift = (3 - (address & 3)) * 8
        if operation == 'read8':
            return (super().read('read32', address & ~3) >> shift) & 255
        if operation == 'read16' and address & 3 in (0, 2):
            return (super().read('read32', address & ~3) >> (16 if address & 3 == 0 else 0)) & 65535
        raise RuntimeError('unexpected read operation')


def cache_fixture(inside):
    old, catalog = metadata.fixture()
    memory = Memory()
    memory.data = old.data.copy()
    entry = catalog['sensors'][0]
    resource, sensor = entry['resource_address'], entry['sensor_address']
    memory.put(resource, 0x80ABCDEF)
    memory.put(resource + 4, 0x2A0)
    memory.put(resource + 8, 0x8080034A)
    # Independently encoded native cache layout: count, two 48-byte rows.
    for offset in range(0x110, 0x2A0, 4):
        memory.put(resource + offset, 0)
    memory.put(resource + 0x110, 2)
    memory.put(resource + 0x120, 0x808008F2)
    memory.put(resource + 0x150, 0x8080046E)
    memory.put(resource + 0x160, (1 << 24) | (int(inside) << 16))
    memory.put(resource + 0x164, 0x446CBBEE)
    memory.put(resource + 0x168, (58 << 24) | 7)
    sensor_handle = 0x40004001
    tables = 0x62000000
    descriptor = tables + 2 * 64
    memory.put(descriptor + 0x10, sensor - 0x100)
    memory.put(descriptor + 0x30, 0x100)
    memory.put(descriptor + 0x34, 0)
    memory.put(resource + 0x104, sensor_handle)
    memory.put(sensor + 0x14, 0)
    memory.put(sensor + 0x40, 0)
    return memory, entry


def main():
    outcomes = [host_case(mode) for mode in ('success', 'uncertain-B', 'owner-change', 'foreign-session')]
    memory, entry = cache_fixture(False)
    a = reader.read_filter(memory, entry)
    memory.put(entry['resource_address'] + 0x160, 0x01010000)
    b = reader.read_filter(memory, entry)
    assert a['non_inside_cache_words'] == b['non_inside_cache_words']
    assert a['predicates']['inside'] == 0 and b['predicates']['inside'] == 1
    memory.put(entry['resource_address'] + 0x160, 0x01000000)
    c = reader.read_filter(memory, entry)
    assert a == c
    outcomes.append(dict(case='native-cache-false-true-false-only-Inside', outcome='passed'))
    for name, edit in [
        ('changed-volume-reference', lambda m,e:m.put(e['resource_address']+0x164,0x446CBBEF)),
        ('changed-operation', lambda m,e:m.put(e['resource_address']+0x160,0)),
        ('changed-Player-selector', lambda m,e:m.put(e['resource_address']+0x120,0x808005F2)),
        ('foreign-controller', lambda m,e:m.put(e['sensor_address'],0xF72ADF7E)),
    ]:
        memory, entry = cache_fixture(False)
        edit(memory, entry)
        try: reader.read_filter(memory, entry)
        except RuntimeError as error: outcomes.append(dict(case=name, refusal=str(error)))
        else: raise AssertionError(name)
    memory, entry = cache_fixture(False)
    memory.put(entry['sensor_address'] + 0x40, 0x00000100)
    assert reader.read_filter(memory, entry)['pending']
    outcomes.append(dict(case='pending-dispatch-is-unready', outcome='passed'))
    clock = [0.0]
    samples = iter([False, False, True])
    value = host.common.await_ready(lambda *args: ({'actual': 'sample'}, next(samples)),
                                   lambda: clock[0], lambda delay: clock.__setitem__(0, clock[0]+delay), 'B', True, True)
    assert value == {'actual':'sample'}
    outcomes.append(dict(case='delayed-application-no-resend', outcome='passed'))
    for name in ('read_crota_volume_inside.py','run_crota_volume_inside.py','prepare_volume_fixture001.py'):
        compile((BASE/name).read_text(),str(BASE/name),'exec')
    output = Path(sys.argv[1])
    value = dict(status='passed',cases=outcomes,
                 actual_writer_fixture='volume-inside-actual-api-json001.json',
                 fixture_sha256=hashlib.sha256((BASE/'volume-inside-actual-api-json001.json').read_bytes()).hexdigest(),
                 limit='Offline actual-helper/JSON/cache rehearsal only; fresh native source/grounded Shielded remains a live gate.')
    with output.open('x') as stream:
        json.dump(value,stream,indent=2);stream.write('\n')
    print(json.dumps(dict(cases=len(outcomes),output=str(output))))


if __name__ == '__main__':
    main()
