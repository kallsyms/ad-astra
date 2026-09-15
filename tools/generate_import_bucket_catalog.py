#!/usr/bin/env python3
"""Export active PS3 inventory reference ranges from package layout metadata."""
import argparse
import hashlib
import json
import struct
from pathlib import Path


def generate(layout, hashes):
    b, ids = layout.read_bytes(), hashes.read_bytes()
    count = struct.unpack_from('>I', b, 0x88)[0]
    assert count == 36
    out = []
    for i in range(count):
        at = 0x8c + i * 20
        index = b[at]
        h = struct.unpack_from('>I', ids, 32 + index * 4)[0]
        start, capacity = struct.unpack_from('>II', b, at + 4)
        shared = b[at + 16] == 1
        assert b[at + 16] in (0, 1)
        out.append(dict(hash=h, index=index, start=start, capacity=capacity, shared=shared))
    assert next(d for d in out if d['hash'] == 2689798308)['start'] == 308
    assert next(d for d in out if d['hash'] == 4046403665)['start'] == 200
    return dict(layoutSHA256=hashlib.sha256(b).hexdigest(), hashesSHA256=hashlib.sha256(ids).hexdigest(), source='80a5f239 / 80801766, 80a5e1fd / 80801937', buckets=out)


if __name__ == '__main__':
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--layout', type=Path, required=True)
    p.add_argument('--hashes', type=Path, required=True)
    p.add_argument('--output', type=Path, required=True)
    a = p.parse_args()
    a.output.write_text(json.dumps(generate(a.layout, a.hashes), indent=2) + '\n')
