#!/usr/bin/env python3
"""Read the exact Crota F15 and its ordinary basic-statistic display cache."""
import math
import struct
import time

KEY = '24c67333'
CHARACTER = 0x2000000021f35ec8
MODEL_ROOT = 0x01acbdf4


class PendingModel(ValueError):
    """Read-only startup/cache prerequisite; no Results request is allowed."""


def pointer(value):
    if not 0x10000 <= value < 0xc0000000 or value & 3:
        raise ValueError('invalid aligned guest pointer')
    return value


def resolve(client, handle):
    if handle == 0xffffffff:
        raise ValueError('absent resource handle')
    u = lambda address: client.read('read32', address)
    tables = pointer(u(pointer(u(0x01896d50))))
    signed = handle if handle < 0x80000000 else handle-0x100000000
    shifted = signed >> 13
    bank = shifted & (((shifted & 0xffffffff) >> 18) | 0x3ff)
    table = pointer(tables+bank*64)
    data, stride, mask = client.read_many([('read32', table+offset) for offset in (0x10, 0x30, 0x34)])
    if not 0 < stride <= 1 << 20:
        raise ValueError('resource stride is outside bounds')
    slot = pointer(pointer(data)+(handle & 0x1fff)*stride)
    return pointer((slot-(u(slot+8) & mask)) & 0xffffffff)


def entry(loaded, family, index, schema):
    matches = [row for row in loaded['sensors']
               if (row['key'], row['variant'], row['index']) == (KEY, family, index)]
    if len(matches) != 1 or matches[0]['auth_schema'] != schema or matches[0]['initial_pending']:
        raise ValueError('unique initialized typed Crota controller required')
    return dict(matches[0])


def binding(client, row):
    u = lambda address: client.read('read32', address)
    base = resolve(client, row['resource_handle'])
    if base+row['resource_offset'] != row['resource_address']:
        raise ValueError('controller registration address changed')
    handle = u(row['resource_address']+0x104)
    sensor = resolve(client, handle)
    if sensor != row['sensor_address'] or handle != row['sensor_handle']:
        raise ValueError('captured full sensor link or resolved address changed')
    expected = [int(KEY, 16), (row['variant'] << 24) | row['index'],
                0xffffffff if row['sense_schema'] is None else int(row['sense_schema'], 16),
                int(row['auth_schema'], 16)]
    if client.read_many([('read32', sensor+4*i) for i in range(4)]) != expected or client.read('read8', sensor+0x15):
        raise ValueError('exact sensor metadata or initialization changed')
    return handle


def prepare(client, loaded, current):
    rows = {}
    for family, index, schema in [(15, 0, '808008d0'), (16, 3, '808008a3')]:
        row = entry(loaded, family, index, schema)
        row['resource_offset'] = row['resource_address']-resolve(client, row['resource_handle'])
        if not 0 <= row['resource_offset'] <= 65536:
            raise ValueError('unexpected controller registration offset')
        row['sensor_handle'] = client.read('read32', row['resource_address']+0x104)
        binding(client, row)
        rows[str(family)] = row
    outer = pointer(client.read('read32', 0x01abc8ac))
    if client.read('read32', outer+0x90) != current:
        raise ValueError('current does not match captured server scope')
    return dict(entries=rows, outer=outer, current=current, registry=loaded['activity_registry'],
                registry_address=loaded['registry_address'])


def current_catalog(client):
    from rpcs3_sensor_catalog import catalog
    return catalog(client)


def registration(client, qualified, catalog_fn):
    loaded = catalog_fn(client)
    if (loaded['activity_registry'], loaded['registry_address']) != (qualified['registry'], qualified['registry_address']):
        raise ValueError('actual activity registry changed')
    for family, index, schema in [(15, 0, '808008d0'), (16, 3, '808008a3')]:
        actual = entry(loaded, family, index, schema)
        original = qualified['entries'][str(family)]
        # These are the actual current registration's full handles, not a
        # guessed generation field in a different native component class.
        for name in ('resource_handle', 'resource_address', 'sensor_address', 'auth_schema', 'sense_schema'):
            if actual[name] != original[name]:
                raise ValueError('actual full controller registration changed: '+name)


def snapshot(client, qualified, expected_phase=3, catalog_fn=current_catalog):
    started = time.time()
    u = lambda address: client.read('read32', address)
    rows = qualified['entries']
    registration(client, qualified, catalog_fn)
    handles = {family: binding(client, row) for family, row in rows.items()}
    if u(0x01abc8ac) != qualified['outer'] or u(qualified['outer']+0x90) != qualified['current']:
        raise ValueError('selected current changed')
    board, life = [rows[str(family)]['resource_address'] for family in (15, 16)]
    phase = client.read('read8', life+0x108)
    if expected_phase == 3 and phase in (0, 1):
        raise PendingModel('ordinary startup has not reached Playing')
    if phase != expected_phase:
        raise ValueError('captured expected lifecycle phase differs')
    authority = board+0x110
    if u(authority) != 1 or (u(authority+0x10) << 32) | u(authority+0x14) != CHARACTER:
        raise ValueError('native scoreboard own row changed')
    if u(authority+0x1c) != 23:
        raise ValueError('native common wire vector capacity changed')
    native_words = client.read_many([('read32', authority+0x20+4*i) for i in range(23)])
    native = [struct.unpack('>f', value.to_bytes(4, 'big'))[0] for value in native_words]
    if not all(math.isfinite(value) for value in native) or any(value != 0 for i, value in enumerate(native) if i != 1) or native[1] not in (0, 8):
        raise ValueError('unexpected native statistic, no Results transition')
    handle = u(board+0x4580)
    if handle != 0x80aae242 or u(authority+0x445c) != 0x811c9dc5:
        raise ValueError('installed Crota definition/default configuration differs')
    definition = resolve(client, handle)
    if u(definition+0x28) != 15:
        raise ValueError('installed Crota descriptor count differs')
    relative = u(definition+0x2c)
    relative = relative if relative < 0x80000000 else relative-0x100000000
    descriptor = pointer(definition+relative+0x3c+20)
    if u(descriptor) != 0x232708fc or client.read('read8', descriptor+12) != 0 or client.read('read8', descriptor+13) != 0:
        raise ValueError('descriptor1 is not the qualified basic Kills integer')
    root = pointer(u(MODEL_ROOT))
    model = pointer(root+0xc58)
    count, high, low, basic_count, value_word = client.read_many([
        ('read32', model+offset) for offset in (0, 0x58, 0x5c, 0xd4, 0xd8)])
    if count == 0:
        raise PendingModel('ordinary display model has no row yet')
    if count != 1 or ((high << 32) | low) != CHARACTER:
        raise ValueError('cached display row is not the same owned character')
    value = struct.unpack('>f', value_word.to_bytes(4, 'big'))[0]
    if basic_count != 1 or value not in (0, 8):
        raise ValueError('cached basic-statistic shape/value differs')
    dirty = client.read('read8', board+0x4584)
    # A moving expected0→8 update can be sampled read-only again. All owner,
    # type, full-generation and configuration disagreements remain terminal.
    final_words = client.read_many([('read32', address) for address in
        (authority+0x24, model, model+0x58, model+0x5c, model+0xd4, model+0xd8, MODEL_ROOT)])
    if final_words[-1] != root:
        raise ValueError('display model owner root changed during read')
    values_held = final_words == [native_words[1], count, high, low, basic_count, value_word, root]
    if (u(0x01abc8ac) != qualified['outer'] or u(qualified['outer']+0x90) != qualified['current']
            or client.read('read8', life+0x108) != expected_phase or u(board+0x4580) != handle
            or handles != {family: binding(client, row) for family, row in rows.items()}):
        raise ValueError('late ownership/lifetime/definition drift')
    registration(client, qualified, catalog_fn)
    return dict(started_unix=started, finished_unix=time.time(), current=qualified['current'], phase=expected_phase,
                character=f'{CHARACTER:016x}', native_statistics=native, definition_handle=f'{handle:08x}',
                descriptor_count=15, kills_descriptor=1, definition_address=definition, configuration='811c9dc5',
                model_root=root, model_address=model, model_count=count, basic_count=basic_count,
                basic_value=value, dirty=dirty, values_held=values_held,
                ready=values_held and native[1] == 8 and value == 8 and dirty == 0 and client.read('read8', board+0x4584) == 0,
                memory_writes=0, guest_calls=0, atomic=False)
