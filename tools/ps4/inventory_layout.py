#!/usr/bin/env python3
"""Join installed Orbis inventory reference ranges to their public bucket hashes."""

import argparse
import hashlib
import json
from pathlib import Path
import struct

from activity_index import array


def decode(layout, hashes):
    if struct.unpack_from('<Q', layout)[0] != len(layout):
        raise ValueError('native inventory layout extent differs')
    identifiers = [struct.unpack_from('<I', hashes, at)[0] for at in array(hashes, 8, 0x808016C6, 4)]
    if len(identifiers) != len(set(identifiers)):
        raise ValueError('duplicate native inventory bucket identity')
    count = struct.unpack_from('<I', layout, 0x8C)[0]
    if not 0 < count <= 128 or 0x90 + count * 20 > len(layout):
        raise ValueError('native inventory layout count outside resource')
    buckets, seen, occupied = [], set(), {False: set(), True: set()}
    for row in range(count):
        at = 0x90 + row * 20
        index, start, capacity = struct.unpack_from('<III', layout, at)
        shared = layout[at + 16]
        if index >= len(identifiers) or index in seen or shared not in (0, 1) or not 0 < capacity <= 340 or start + capacity > 340:
            raise ValueError('invalid native inventory bucket range')
        positions = set(range(start, start + capacity))
        if occupied[bool(shared)] & positions:
            raise ValueError('overlapping native inventory bucket ranges')
        occupied[bool(shared)] |= positions
        seen.add(index)
        buckets.append(dict(hash=identifiers[index], index=index, start=start, capacity=capacity,
                            shared=bool(shared), source_offset=at,
                            unqualified_tail_hex=layout[at + 12:at + 20].hex()))
    return dict(version=1, build=56578, character_reference_capacity=340,
                source=dict(layout_tag='80a5ffb6', layout_class='80801766', hashes_tag='80a5e238', hashes_class='80801937',
                            layout_sha256=hashlib.sha256(layout).hexdigest(), hashes_sha256=hashlib.sha256(hashes).hexdigest()),
                bucket_hash_order=identifiers, buckets=buckets)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--layout', type=Path, required=True)
    parser.add_argument('--hashes', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    parser.add_argument('--wire-descriptors', type=Path, required=True)
    args = parser.parse_args()
    result = decode(args.layout.read_bytes(), args.hashes.read_bytes())
    wire_data = args.wire_descriptors.read_bytes()
    wire = {row['tag']: row for row in json.loads(wire_data)}
    if (wire[0x80801714]['fields'][3]['child_tag'] != 0x80800F9F or
            wire[0x80800F9F]['fields'][1]['child_tag'] != 0x80800FA1 or
            wire[0x80800FA1]['array_capacity'] != result['character_reference_capacity']):
        raise ValueError('native character reference wire path/capacity differs')
    result['source']['wire_descriptors_sha256'] = hashlib.sha256(wire_data).hexdigest()
    result['wire_reference_array'] = wire[0x80800FA1]
    args.output.write_text(json.dumps(result, indent=2) + '\n')
    print(f"{len(result['buckets'])} installed bucket ranges joined by public hash")


if __name__ == '__main__':
    main()
