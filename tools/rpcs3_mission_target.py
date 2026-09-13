#!/usr/bin/env python3
"""Read-only lookup of the Gotra unit validated in The Dark Within.

Run beside rpcs3ctl.py in the custom Linux container. Definition80cd0476 was
correlated with the visible Gotra, Eir Spawn nameplate. No enemy state is written.
"""
import json
import math
import os
from pathlib import Path
import re
import struct

UUID = 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'
STRIDE = 0xC0
DEFINITION = 0x80CD0476


def find_target(data, table, resolve, words):
    if len(data) != STRIDE*8192:
        raise RuntimeError('short entity table')
    found = []
    for index in range(8192):
        row = data[index*STRIDE:(index+1)*STRIDE]
        flags = struct.unpack_from('>I', row, 4)[0]
        owner = struct.unpack_from('>I', row, 12)[0]
        if flags != 0x0009C020 or owner == 0xFFFFFFFF:
            continue
        obj = resolve(struct.unpack_from('>I', row, 0x3C)[0])
        if obj is None:
            continue
        header = words(obj, 16)
        address = table+index*STRIDE
        if (header[1] != DEFINITION or header[15] != owner
                or words(address+12, 1)[0] != owner):
            continue
        position = list(struct.unpack_from('>3f', row, 0x90))
        if not all(math.isfinite(v) and abs(v) < 10000 for v in position):
            raise RuntimeError('invalid target position')
        found.append(dict(owner=owner, address=address+0x90,
                          position=position, definition=f'{DEFINITION:08x}'))
    if len(found) != 1:
        raise RuntimeError(f'expected one current Gotra unit, found{len(found)}')
    return found[0]


def main():
    from rpcs3ctl import PineClient, read_pid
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
    print(json.dumps(find_target(data, table, resolve, words)))


if __name__ == '__main__':
    main()
