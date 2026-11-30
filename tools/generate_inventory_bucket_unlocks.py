#!/usr/bin/env python3
"""Extract PS3 equipment discovery gates from the active inventory UI table."""
import argparse
import hashlib
import struct
from pathlib import Path

from json_artifact import write_json


def generate(path):
    data = path.read_bytes()
    digest = hashlib.sha256(data).hexdigest()
    if digest != '590d60d54322d9f72c85c2b01f7a11ef074a745401549bd52fc16ad35b928985':
        raise ValueError('expected active ps3_investment_globals_012f_4 / 80a5f21e')
    count = struct.unpack_from('>I', data, 4)[0]
    assert count == 31 and struct.unpack_from('>I', data, 0x14)[0] == 0x80803472
    gates = []
    for index in range(count):
        offset = 0x20 + 0x34 * index
        bucket = struct.unpack_from('>I', data, offset)[0]
        flag = struct.unpack_from('>H', data, offset + 0x24)[0]
        slot = data[offset + 0x30]
        # The other gates concern non-equipment categories; possession alone
        # has not been established as sufficient evidence to unlock those.
        if flag == 0xffff or slot == 0xff:
            continue
        gates.append(dict(bucketHash=bucket, runtimeFlag=flag, equipmentSlot=slot,
                          lockedMessageHash=struct.unpack_from('>I', data, offset + 0x2c)[0]))
    return dict(source='ps3_investment_globals_012f_4 / 80a5f21e / 80803480',
                sha256=digest, gates=gates)


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('row', type=Path)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    write_json(args.output, generate(args.row), indent=2)
