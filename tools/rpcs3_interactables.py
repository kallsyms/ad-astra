#!/usr/bin/env python3
"""Read Destiny 1.24's registered interactable components through PINE.

Run beside rpcs3ctl.py on the emulator host. This neither creates objects nor
changes their state. A registered component is not necessarily usable; an
absent entry does not rule out another interaction mechanism.
"""
import argparse
import json
import math
import struct
from pathlib import Path

from rpcs3ctl import PineClient


def catalog(client):
    if (client.query_string('id') != 'NPUB31202'
            or client.query_string('game-version') != '01.24'
            or client.status()['status'] != 'running'):
        raise RuntimeError('expected running Destiny NPUB31202 01.24')

    def u(address):
        return client.read('read32', address)

    def words(address, count):
        return client.read_many([('read32', address + 4*i) for i in range(count)])

    tables = u(u(0x01896D50))

    def resolve(handle):
        table = tables + ((handle >> 13) & 1023)*64
        data = u(table + 0x10)
        stride, mask = words(table + 0x30, 2)
        if not 0 < stride <= 0x100000:
            raise RuntimeError('invalid resource stride')
        slot = data + (handle & 8191)*stride
        # The stored displacement can be negative in 32-bit guest arithmetic.
        return (slot - (u(slot + 8) & mask)) & 0xffffffff

    # 004cd8f0 registers "interactable component list"; 004cdb38 returns its
    # first (resource handle, node offset). Nodes contain next/previous pairs.
    root = u(0x01AD704C)
    if not 0x60000000 <= root < 0x70000000:
        raise RuntimeError('interactable list not initialized')
    head, offset, tail, tail_offset = words(root, 4)
    entity_table, entity_stride = u(0x01A1D9E8), u(0x01A1D9EC)
    if entity_stride != 0xc0 or not 0x60000000 <= entity_table < 0x68000000:
        raise RuntimeError('unexpected entity table')
    components, seen = [], set()
    previous = (0xffffffff, 0)
    while head != 0xffffffff:
        if len(components) >= 512 or (head, offset) in seen or offset != 0x140:
            raise RuntimeError('unexpected interactable list shape')
        seen.add((head, offset))
        obj = resolve(head)
        if not 0x60000000 <= obj < 0x70000000:
            raise RuntimeError('component outside expected arena')
        definition, _, type_tag, _, _, own_handle, _, owner = words(obj, 8)
        links = words(obj + offset, 4)
        if own_handle != head or tuple(links[2:]) != previous:
            raise RuntimeError('interactable list changed or resource is stale; retry')
        item = dict(handle=f'{head:08x}', component_address=obj,
                    definition_tag=f'{definition:08x}', type_tag=f'{type_tag:08x}',
                    entity_owner=f'{owner:08x}')
        entity = entity_table + (owner & 8191)*entity_stride
        if owner != 0xffffffff and u(entity + 0xc) == owner:
            raw = b''.join(v.to_bytes(4, 'big') for v in words(entity + 0x90, 3))
            position = struct.unpack('>fff', raw)
            if not all(math.isfinite(v) and abs(v) < 100000 for v in position):
                raise RuntimeError('invalid interactable position')
            item['position'] = list(position)
        components.append(item)
        previous = (head, offset)
        head, offset = links[:2]
    if previous != (tail, tail_offset):
        raise RuntimeError('interactable tail changed; retry')
    return dict(game_uuid=client.query_string('uuid'), components=components)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--ipc-port', type=int, default=28012)
    parser.add_argument('--near', type=float, nargs=3, metavar=('X', 'Y', 'Z'))
    parser.add_argument('--output', type=Path)
    args = parser.parse_args()
    result = catalog(PineClient(args.ipc_port))
    if args.near:
        for item in result['components']:
            if 'position' in item:
                item['distance'] = math.dist(item['position'], args.near)
        result['components'].sort(key=lambda item: item.get('distance', math.inf))
    text = json.dumps(result, indent=2) + '\n'
    if args.output:
        args.output.write_text(text)
    else:
        print(text, end='')


if __name__ == '__main__':
    main()
