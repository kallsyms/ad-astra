#!/usr/bin/env python3
"""Export PS3 character progression slots and public rank thresholds for import."""
import argparse
import hashlib
import json
import sqlite3
import struct
from pathlib import Path


def generate(table, manifest):
    b = table.read_bytes()
    u = lambda at: struct.unpack_from('>I', b, at)[0]
    start, count = 16 + u(16) + 16, u(12)
    assert count == 37 and start + count * 8 == len(b)
    con = sqlite3.connect(f'file:{manifest}?mode=ro', uri=True)
    defs = {d['progressionHash']: d for row, in con.execute('SELECT json FROM DestinyProgressionDefinition') for d in [json.loads(row)]}
    rows = []
    for slot in range(count):
        h, runtime, reserved = struct.unpack_from('>IHH', b, start + slot * 8)
        assert reserved == 0
        d = defs.get(h, {'name': '', 'repeatLastStep': False})
        rows.append(dict(hash=h, slot=slot, runtime=runtime, name=d['name'], repeat=d['repeatLastStep'], steps=[s['progressTotal'] for s in d.get('steps', [])]))
    assert rows[3]['hash'] == 3298204156 and rows[17]['hash'] == 3233510749
    return dict(source='80a60da6 / 808010e1, character array', tableSHA256=hashlib.sha256(b).hexdigest(), manifestSHA256=hashlib.sha256(manifest.read_bytes()).hexdigest(), progressions=rows)


if __name__ == '__main__':
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--table', type=Path, required=True)
    p.add_argument('--manifest', type=Path, required=True)
    p.add_argument('--output', type=Path, required=True)
    a = p.parse_args()
    a.output.write_text(json.dumps(generate(a.table, a.manifest), indent=2) + '\n')
