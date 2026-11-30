#!/usr/bin/env python3
"""Extract cryptarch sales and a deliberately reconstructed preservation loot pool.

Vendor rows must come from the validated active PS3 1.24 package chain. The
manifest supplies names/source attribution, not a recovered retail roll table.
"""
import argparse
import gzip
import hashlib
import json
import sqlite3
import struct
from pathlib import Path

VENDORS = ((17, 4269570979, '80a633c4'), (37, 1303406887, '80a633d8'))
ORDINARY_VENDORS = {1720938419, 2480320429, 321228980, 353834582,
                    1482793537, 1362425043, 2179714245}


def array(data, offset, count, kind, stride):
    target = offset + struct.unpack_from('>I', data, offset)[0]
    assert struct.unpack_from('>4I', data, target) == (count, kind, 0, 0)
    assert target + 16 + count * stride <= len(data)
    return target + 16


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--vendor-rows', type=Path, required=True)
    parser.add_argument('--manifest', type=Path, required=True)
    parser.add_argument('--items', type=Path, default=Path('v2/internal/investment/api_items.json.gz'))
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    items_path = args.items
    if not items_path.exists() and items_path.suffix != '.gz':
        gz_path = items_path.with_suffix(items_path.suffix + '.gz')
        if gz_path.exists():
            items_path = gz_path
    if items_path.suffix == '.gz':
        with gzip.open(items_path, 'rt', encoding='utf-8') as handle:
            items = json.load(handle)['items']
    else:
        items = json.loads(items_path.read_text())['items']
    by_kind = {d['rawBAPKind']: d for d in items}
    by_hash = {d['itemHash']: d for d in items}
    sales, provenance = [], []
    for vendor, public_hash, tag in VENDORS:
        paths = list(args.vendor_rows.glob(tag + '_*.bin'))
        assert len(paths) == 1
        data = paths[0].read_bytes()
        assert struct.unpack_from('>I', data, 4)[0] == public_hash
        count = struct.unpack_from('>I', data, 0x1c)[0]
        start = array(data, 0x20, count, 0x808016df, 84)
        provenance.append(dict(vendor=vendor, hash=public_hash, tag=tag,
                               sha256=hashlib.sha256(data).hexdigest()))
        for sale in range(count):
            pos = start + sale * 84
            costs = struct.unpack_from('>I', data, pos + 12)[0]
            if costs != 1:
                continue
            cost = array(data, pos + 16, costs, 0x808019f7, 8)
            quantity, compact, reserved = struct.unpack_from('>IHH', data, cost)
            assert reserved == 0
            kind = compact | 0x8000
            definition = by_kind.get(kind)
            if not definition or definition['itemType'] != 8:
                continue
            reward = struct.unpack_from('>H', data, pos + 40)[0] | 0x8000
            reward_quantity = struct.unpack_from('>I', data, pos + 44)[0]
            proxy = by_kind[reward]
            assert quantity == reward_quantity == 1
            assert proxy['bucketTypeHash'] == definition['bucketTypeHash']
            assert proxy['tierType'] == definition['tierType']
            sales.append(dict(vendor=vendor, sale=sale, costKind=kind,
                              rewardProxyKind=reward))
    pool = []
    with sqlite3.connect(args.manifest) as connection:
        for row in connection.execute('SELECT json FROM DestinyInventoryItemDefinition'):
            manifest = json.loads(row[0])
            d = by_hash.get(manifest['itemHash'])
            if not d or not d['equippable'] or d['itemType'] not in (2, 3):
                continue
            kind, tier = d['rawBAPKind'], d['tierType']
            # Reviewed classic ordinary armor families and weapon definitions.
            # Rarity filtering excludes the raid weapons inside the weapon span.
            classic = tier in (3, 4) and any(lo <= kind <= hi for lo, hi in (
                (0x8054, 0x808f), (0x8110, 0x814b), (0x81cc, 0x8207), (0x8890, 0x8909)))
            sources = sorted(set(manifest.get('sourceHashes', [])) & ORDINARY_VENDORS)
            if not classic and not (tier in (5, 6) and sources):
                continue
            pool.append(dict(kind=kind, hash=d['itemHash'], name=d['itemName'],
                             sources=sources, policy='classic-world-gear' if classic else 'ordinary-vendor-gear'))
    output = dict(policy='same-rarity-bucket-class-v1', vendorRows=provenance,
                  sales=sales, pool=sorted(pool, key=lambda d: d['kind']))
    args.output.write_text(json.dumps(output, indent=2) + '\n')


if __name__ == '__main__':
    main()
