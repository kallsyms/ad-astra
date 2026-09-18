#!/usr/bin/env python3
"""Export authored PS3 1.24 trigger geometry from selected tag_meta configs.

Coordinates describe authored volumes, not safe player landings. Sensor enable
state, ownership and mission conditions are separate from this geometry.
"""
import argparse
import hashlib
import json
import math
from pathlib import Path
import struct

from package_sensor_catalog import array, name_at, word


def floats(blob, offset, count):
    if offset < 0 or offset + count * 4 > len(blob):
        raise ValueError(f'float array outside tag at {offset:#x}')
    values = list(struct.unpack_from(f'>{count}f', blob, offset))
    if not all(math.isfinite(value) for value in values):
        raise ValueError(f'nonfinite geometry at {offset:#x}')
    return values


def parse_volumes(blob):
    if word(blob, 0) != len(blob) or word(blob, 0x38) != 0x80800937:
        raise ValueError('expected a sized 80800937 trigger-volume config')
    descriptor = word(blob, 0x40)
    if word(blob, descriptor - 4) != 0x8080067a or word(blob, descriptor + 8) != 0x80800937:
        raise ValueError('unsupported trigger-volume descriptor')
    result = []
    for offset in array(blob, descriptor + 0x28, 0x8080082a, 240):
        registry, slot = word(blob, offset + 8), word(blob, offset + 12)
        if slot >> 24 != 58:
            raise ValueError('volume reference is not family58')
        minimum = floats(blob, offset + 160, 3)
        maximum = floats(blob, offset + 176, 3)
        if any(low > high for low, high in zip(minimum, maximum)):
            raise ValueError('inverted volume bounds')
        result.append(dict(
            name=name_at(blob, offset), key=f'{registry:08x}:58:{slot & 0xffffff}',
            map_bubble=struct.unpack_from('>i', blob, offset + 16)[0], offset=offset,
            minimum=minimum, maximum=maximum,
            vertices=[floats(blob, vertex, 3)
                      for vertex in array(blob, offset + 192, 0x80800094, 16)],
            # Preserve the authored transform rather than silently treating
            # every config as having the identity transform seen in our pilots.
            transform=dict(quaternion=floats(blob, offset + 48, 4),
                           position=floats(blob, offset + 64, 3),
                           scale=floats(blob, offset + 76, 1)[0]),
        ))
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('configs', type=Path, nargs='+', help='selected 80800861 tag_meta files with component80800937')
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    sources = []
    for path in args.configs:
        blob = path.read_bytes()
        sources.append(dict(filename=path.name, sha256=hashlib.sha256(blob).hexdigest(),
                            volumes=parse_volumes(blob)))
    args.output.write_text(json.dumps(dict(
        format_version=1, game='Destiny PS3 1.24',
        scope='Authored geometry only; no safe landing, admission or trigger activation inferred.',
        sources=sources), indent=2) + '\n')


if __name__ == '__main__':
    main()
