#!/usr/bin/env python3
"""Join public objective definitions to the v1.24 active compact-item table."""
import argparse
import hashlib
import json
import sqlite3
import struct
from pathlib import Path

from json_artifact import write_json


def generate(manifest, kinds, include_item_kinds=()):
    con = sqlite3.connect(f'file:{manifest.resolve()}?mode=ro', uri=True)
    objectives = {d['objectiveHash']: d['completionValue'] for (raw,) in
                  con.execute('SELECT json FROM DestinyObjectiveDefinition') for d in [json.loads(raw)]}
    items = {d['itemHash']: d for (raw,) in
             con.execute('SELECT json FROM DestinyInventoryItemDefinition') for d in [json.loads(raw)]}
    con.close()
    data = kinds.read_bytes()
    if len(data) < 32 or (len(data) - 32) % 12:
        raise ValueError('expected 32-byte header plus 12-byte kind records')
    records = []
    for index, offset in enumerate(range(32, len(data), 12)):
        public_hash, _, _tag = struct.unpack_from('>III', data, offset)
        item = items.get(public_hash)
        if not item or (item.get('itemType') not in (4, 12)
                        and (0x8000 | index) not in include_item_kinds):
            continue
        hashes = item.get('objectiveHashes', [])
        if not hashes:
            continue
        if len(hashes) > 8 or len(set(hashes)) != len(hashes):
            raise ValueError(f'unsupported objective list for {public_hash}')
        targets = [objectives[h] for h in hashes]
        if any(not 0 < v <= 0x7fffffff for v in targets):
            continue  # No numeric completion target; cannot evaluate a counter.
        records.append(dict(raw_kind=0x8000 | index, public_hash=public_hash,
                            name=item['itemName'], objectives=[dict(hash=h, target=t)
                            for h, t in zip(hashes, targets)]))
    return dict(kind_table_sha256=hashlib.sha256(data).hexdigest(),
                manifest_sha256=hashlib.sha256(manifest.read_bytes()).hexdigest(), quests=records)


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--manifest', required=True, type=Path)
    p.add_argument('--kind-table', required=True, type=Path)
    p.add_argument('--output', required=True, type=Path)
    p.add_argument('--include-item-kind', type=lambda value: int(value, 0),
                   action='append', default=[],
                   help='also export numeric objectives for an explicitly qualified non-journal item')
    a = p.parse_args()
    write_json(a.output, generate(a.manifest, a.kind_table, a.include_item_kind), indent=2)


if __name__ == '__main__':
    main()
