#!/usr/bin/env python3
"""Read native damage meters from an exact owned player or supplied target binding.

The target owner/component must first be joined to the current source F4 by the
trial owner. This tool never scans for an enemy by position or writes memory.
"""

import argparse
import gzip
import hashlib
import json
import math
from pathlib import Path
import struct
import time

from assist_memory import Memory
from player_position import OBJECTS
from vitality_assist import discover

GUEST_BASE = 0x400000


def resource(memory, handle):
    tables = memory.pointer(memory.pointer(GUEST_BASE + 0x1A238A0))
    signed = (handle - (1 << 32) if handle >> 31 else handle) >> 13
    bank = signed & (((signed & 0xFFFFFFFF) >> 18) | 0x3FF)
    table = tables + bank * 64
    stride = memory.u32(table + 0x30)
    if not 0 < stride <= 4096:
        raise ValueError('resource stride differs')
    slot = memory.pointer(table + 0x10) + (handle & 8191) * stride
    return (slot - (memory.read(table + 0x34, 'i')[0] & memory.pointer(slot + 8))) % (1 << 64)


def managed_binding(memory, contract, config, handle, owner):
    if f'{config:08x}' not in contract['managed_node_configs']:
        raise ValueError('unqualified managed node source')
    manager = GUEST_BASE + 0x25D9B50
    count, capacity = memory.u32(manager + 0x98), memory.u32(manager + 0x94)
    if memory.u32(manager + 0x90) != 56 or not 0 < count <= capacity <= 1024:
        raise ValueError('managed allocation array differs')
    ordinal = handle & 8191
    if ordinal >= count:
        raise ValueError('managed node outside current allocation array')
    row = memory.pointer(manager + 0x88) + ordinal * 56
    tag = memory.u32(row + 32)
    if tag == 0xFFFFFFFF:
        raise ValueError('managed node allocation retired')
    runtime = resource(memory, tag) + memory.pointer(row + 40)
    expected = struct.pack('<IIQQ', config, 0, 1048, 0x808007DD)
    if memory.read(runtime, '24s')[0] != expected or memory.u32(runtime + 32) != handle:
        raise ValueError('managed node source or allocation generation differs')
    weak = memory.read(runtime + 0x390, 'II')
    if weak[1] != owner:
        raise ValueError('managed node no longer binds the supplied target owner')
    return runtime, weak


def load_contract(path):
    blob = path.read_bytes()
    value = json.loads(gzip.decompress(blob) if blob[:2] == b'\x1f\x8b' else blob)
    if value['version'] != 1 or value['build'] != 56578:
        raise ValueError('unsupported damage contract')
    return value


def check_image(memory, contract):
    for function in contract['functions'].values():
        start, end = int(function['start'], 16), int(function['end'], 16)
        if not 0 < end - start <= 8192:
            raise ValueError('unbounded native function fingerprint')
        actual = memory.read(GUEST_BASE + start, f'{end - start}s')[0]
        if hashlib.sha256(actual).hexdigest() != function['sha256']:
            raise ValueError('native damage getter fingerprint differs')


def array(memory, base, offset, count, schema, stride):
    header = base + offset + 8 + memory.read(base + offset + 8, 'q')[0]
    if (memory.pointer(base + offset) != count or
            memory.u32(header - 4) != 0x80800184 or
            memory.pointer(header) != count or memory.u32(header + 8) != schema):
        raise ValueError('native damage meter array differs')
    return memory.read(header + 16, f'{count * stride}s')[0]


def decode_meters(definition, fractions, secondary, base_vitality, stat0, stat3):
    def multiply(left, right):
        return struct.unpack('<f', struct.pack('<f', left * right))[0]

    result = []
    for index, meter in enumerate(definition['meters']):
        fraction = struct.unpack_from('<f', fractions, index * 4)[0]
        other = struct.unpack_from('<f', secondary, index * 40 + 0x24)[0]
        flags = meter['flags']
        maximum = (stat3 if flags & 2 else stat0 if flags & 4 else
                   multiply(meter['scale'], base_vitality))
        if not all(math.isfinite(value) for value in (fraction, other, maximum)) or maximum < 0:
            raise ValueError('nonfinite or negative native meter value')
        result.append(dict(index=index, current_fraction=fraction,
                           secondary_fraction=other, unmodified_maximum=maximum,
                           current_unmodified_value=multiply(maximum, fraction),
                           secondary_unmodified_value=multiply(maximum, other)))
    return result


def guard_target(memory, owner, component, definition):
    memory.check_process()
    if owner == 0xFFFFFFFF or memory.u32(OBJECTS + 16) != 0xF0:
        raise ValueError('invalid target owner or object pool')
    obj = memory.pointer(OBJECTS + 8) + (owner & 8191) * 0xF0
    if memory.u32(obj + 12) != owner:
        raise ValueError('target object retired or reused')
    base = memory.resolve(component)
    if (memory.u32(base + 0x2C) != owner or
            memory.u32(base) != int(definition['definition'], 16) or
            memory.pointer(base + 8) != definition['view'] or
            memory.u32(base + 16) != int(definition['schema'], 16)):
        raise ValueError('target damage component identity differs')
    return base


def observe(memory, contract, owner, component, definition, player=None):
    base = guard_target(memory, owner, component, definition)
    count = len(definition['meters'])
    if not 0 < count <= 16:
        raise ValueError('unbounded meter count')
    current = array(memory, base, 0x2F0, count, 0x808028DF, 4)
    secondary = array(memory, base, 0x318, count, 0x80802C31, 40)
    base_vitality = memory.read(base + 0x310, 'f')[0]
    stat0, stat3 = memory.read(base + 0x34, 'f')[0], memory.read(base + 0xC4, 'f')[0]
    dead = bool(memory.read(base + 0x30C, 'B')[0] & 1)
    meters = decode_meters(definition, current, secondary, base_vitality, stat0, stat3)
    if guard_target(memory, owner, component, definition) != base:
        raise ValueError('damage component moved during observation')
    if (array(memory, base, 0x2F0, count, 0x808028DF, 4) != current or
            array(memory, base, 0x318, count, 0x80802C31, 40) != secondary):
        raise ValueError('native meters changed during observation; take a new sample')
    if (bool(memory.read(base + 0x30C, 'B')[0] & 1) != dead or
            memory.read(base + 0x310, 'f')[0] != base_vitality or
            memory.read(base + 0x34, 'f')[0] != stat0 or
            memory.read(base + 0xC4, 'f')[0] != stat3):
        raise ValueError('native damage state changed during observation')
    if player is not None:
        memory.guard_player(player)
    return dict(at_unix=time.time(), pid=memory.pid, start_ticks=memory.start_ticks,
                owner=f'{owner:08x}', component=f'{component:08x}',
                definition=definition['definition'], view=definition['view'],
                native_dead_bit=dead, base_vitality=base_vitality, meters=meters,
                limits=contract['limits'], read_only=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('pid', type=int)
    parser.add_argument('--start-ticks', type=int, required=True)
    parser.add_argument('--contract', type=Path, required=True)
    parser.add_argument('--owner', type=lambda value: int(value, 16))
    parser.add_argument('--component', type=lambda value: int(value, 16))
    parser.add_argument('--managed-config', type=lambda value: int(value, 16))
    parser.add_argument('--managed-handle', type=lambda value: int(value, 16))
    args = parser.parse_args()
    if (args.owner is None) != (args.component is None):
        parser.error('target observation requires both --owner and --component')
    if ((args.owner is not None) != (args.managed_config is not None) or
            (args.owner is not None) != (args.managed_handle is not None)):
        parser.error('target observation also requires its source --managed-config and --managed-handle')
    memory = None
    try:
        contract = load_contract(args.contract)
        memory = Memory(args.pid, writable=False)
        if memory.start_ticks != args.start_ticks:
            raise ValueError('owned process lifetime differs')
        check_image(memory, contract)
        if args.owner is None:
            player, component = discover(memory)
            definition = contract['definitions'][0]
            owner, handle = player['owner'], component['handle']
        else:
            player, definition = None, contract['definitions'][1]
            owner, handle = args.owner, args.component
        binding = None
        if player is None:
            binding = managed_binding(memory, contract, args.managed_config,
                                      args.managed_handle, owner)
        result = observe(memory, contract, owner, handle, definition, player)
        if binding is not None:
            if binding != managed_binding(memory, contract, args.managed_config,
                                          args.managed_handle, owner):
                raise ValueError('managed node binding changed during observation')
            result['managed_config'] = f'{args.managed_config:08x}'
            result['managed_handle'] = f'{args.managed_handle:08x}'
        print(json.dumps(result), flush=True)
    except (OSError, ValueError, KeyError, OverflowError, struct.error) as error:
        parser.exit(1, f'{error}\n')
    finally:
        if memory is not None:
            memory.close()


if __name__ == '__main__':
    main()
