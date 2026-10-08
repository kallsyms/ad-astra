#!/usr/bin/env python3
"""Read-only lookup of live units using the validated Destiny entity layout.

Run beside rpcs3ctl.py in the custom Linux container. Definition80cd0476 was
correlated with the visible Gotra, Eir Spawn nameplate and remains the default
lookup. --list returns matching units without assigning inferred names or
claiming that each unit is alive. No enemy state is written.
"""
import argparse
import json
import math
import os
from pathlib import Path
import re
import struct

UUID = 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'
STRIDE = 0xC0
DEFINITION = 0x80CD0476
# Additional owned-object flags observed in Dock13. 9c030 can return to
# 9c020 during combat; none of these flags establishes a living NPC or death.
# Warmind N2 Stealth Vandal kept its validated owner/resource while changing
# 9c020 to9e020 during approach. This does not establish the meaning of bit0x2000.
# Devils Lair U: sq_tank membership resolved owner1023115550 to definition
# 80ccb8ee with flags9d020; the same resource-owner guards held. This is an
# observed layout variant, not an inferred alive flag or safe landing point.
# Crota's bound actor10 retained its full entity owner and damage components
# across9d020/9d030/9f020/9f030 transitions. These bits are not death indicators.
UNIT_FLAGS = frozenset((0x9C020, 0x9C030, 0x9CC20, 0x5C020, 0x9E020, 0x9D020, 0x9D030, 0x9F020, 0x9F030))


def find_targets(data, table, resolve, words, definition=None):
    if len(data) != STRIDE*8192:
        raise RuntimeError('short entity table')
    found = []
    for index in range(8192):
        row = data[index*STRIDE:(index+1)*STRIDE]
        flags = struct.unpack_from('>I', row, 4)[0]
        owner = struct.unpack_from('>I', row, 12)[0]
        if flags not in UNIT_FLAGS or owner == 0xFFFFFFFF or owner & 0x1FFF != index:
            continue
        obj = resolve(struct.unpack_from('>I', row, 0x3C)[0])
        if obj is None:
            continue
        header = words(obj, 16)
        address = table+index*STRIDE
        if ((definition is not None and header[1] != definition) or header[15] != owner
                or words(address+12, 1)[0] != owner):
            continue
        position = list(struct.unpack_from('>3f', row, 0x90))
        if not all(math.isfinite(v) and abs(v) < 10000 for v in position):
            raise RuntimeError('invalid target position')
        found.append(dict(owner=owner, flags=flags, address=address+0x90,
                          position=position, definition=f'{header[1]:08x}'))
    return found


def find_target(data, table, resolve, words):
    found = find_targets(data, table, resolve, words, DEFINITION)
    if len(found) != 1:
        raise RuntimeError(f'expected one current Gotra unit, found{len(found)}')
    return found[0]


def main():
    from rpcs3ctl import PineClient, read_pid
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--list', action='store_true', help='Read all live units matching the validated entity layout, without inferring names')
    args = parser.parse_args()
    client = PineClient()
    if client.query_string('uuid') != UUID:
        raise RuntimeError('unsupported executable')
    def words(address, count):
        return client.read_many([('read32', address+4*i) for i in range(count)])
    def u(address):
        return client.read('read32', address)
    table, stride = words(0x01A1D9E8, 2)
    if stride != STRIDE or not 0x60000000 <= table < 0x68000000:
        raise RuntimeError('unexpected entity table')
    pid = read_pid()
    if not pid or Path(f'/proc/{pid}/comm').read_text().strip() != 'rpcs3':
        raise RuntimeError('owned RPCS3 process required')
    with Path('/root/.cache/rpcs3/RPCS3.log').open(errors='replace') as log:
        match = re.search(r'vm::g_base_addr = ([0-9a-fA-F]+)', log.read(1048576))
    if not match:
        raise RuntimeError('guest mapping unavailable')
    base = int(match[1], 16)
    fd = os.open(f'/proc/{pid}/mem', os.O_RDONLY)
    try:
        if os.pread(fd, 4, base+0x10000) != struct.pack('>I', u(0x10000)):
            raise RuntimeError('PINE mapping mismatch')
        data = os.pread(fd, stride*8192, base+table)
    finally:
        os.close(fd)
    tables = u(u(0x01896D50))
    def resolve(handle):
        if handle == 0xFFFFFFFF:
            return None
        slot_table = tables+((handle >> 13) & 1023)*64
        entries = u(slot_table+16)
        size, mask = words(slot_table+48, 2)
        if not 0 < size <= 1 << 20:
            raise RuntimeError('invalid resource stride')
        slot = entries+(handle & 8191)*size
        return (slot-(u(slot+8) & mask)) & 0xFFFFFFFF
    result = find_targets(data, table, resolve, words) if args.list else find_target(data, table, resolve, words)
    print(json.dumps(result))


if __name__ == '__main__':
    main()
