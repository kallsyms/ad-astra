#!/usr/bin/env python3
"""Extract quest order and advertised reward values, cross-checking package rows.

Read-only research catalog: a successor is not permission to advance, and a
reward value is not an executable retail grant/roll policy. Package rows must
match the active 1.24 kind table (0131 patch4 for the observed definitions).
"""
import argparse
import hashlib
import json
import struct
from pathlib import Path

from find_package_showcase_candidates import parse_active_kind_table, load_inventory_definitions


def u32(data, offset):
    if offset < 0 or offset + 4 > len(data):
        raise ValueError('truncated definition')
    return struct.unpack_from('>I', data, offset)[0]


def component(data, offset, schema):
    relative = u32(data, offset)
    if relative == 0:
        return None
    target = offset + relative
    if u32(data, target - 4) != schema:
        raise ValueError(f'unexpected component at {offset:#x}; expected {schema:08x}')
    return target


def decode_package(data):
    if len(data) < 0x4c or u32(data, 0) != len(data):
        raise ValueError('expected extracted 80801806 row with size prefix')
    result = dict(public_hash=u32(data, 0x30), rewards=[], steps=None)
    reward = component(data, 0x2c, 0x80801908)
    if reward is not None:
        count = u32(data, reward)
        if count > 6:
            raise ValueError('reward count exceeds six fixed slots')
        for i in range(6):
            offset = reward + 4 + 8*i
            kind_word, amount = u32(data, offset), u32(data, offset+4)
            kind = kind_word >> 16
            if kind_word & 0xffff:
                raise ValueError('nonzero reward reserved halfword')
            if i < count:
                if kind >= 0x8000:
                    raise ValueError('invalid reward compact index')
                result['rewards'].append(dict(raw_kind=kind | 0x8000, amount=amount))
            elif kind != 0xffff or amount:
                raise ValueError('nonempty unused reward slot')
    quest = component(data, 0x1c, 0x808019e0)
    if quest is not None:
        count = u32(data, quest)
        if not 0 < count <= 1024:
            raise ValueError('unsupported quest step count')
        array = quest + 4 + u32(data, quest+4)
        if (u32(data, array-4), u32(data, array), u32(data, array+4),
                u32(data, array+8), u32(data, array+12)) != (0x80800184, count, 0x80801a1b, 0, 0):
            raise ValueError('invalid ordered quest array')
        steps = []
        for i in range(count):
            rank, word = u32(data, array+16+8*i), u32(data, array+20+8*i)
            if word & 0xffff or word >> 16 >= 0x8000:
                raise ValueError('invalid quest step compact index')
            steps.append(dict(order=rank, raw_kind=(word >> 16) | 0x8000))
        if any(a['order'] >= b['order'] for a, b in zip(steps, steps[1:])):
            raise ValueError('quest order is not strictly increasing')
        if len({s['raw_kind'] for s in steps}) != count:
            raise ValueError('duplicate quest step')
        result['steps'] = steps
    return result


def analyze(manifest, kind_table, row_dirs):
    kinds = parse_active_kind_table(kind_table)
    by_hash = {r['public_hash']: r for r in kinds}
    by_kind = {r['raw_bap_kind']: r for r in kinds}
    by_tag = {r['definition_tag']: r for r in kinds}
    items = load_inventory_definitions(manifest)

    def identity(h):
        return dict(public_hash=h, name=items.get(h, {}).get('itemName', ''),
                    raw_kind=by_hash.get(h, {}).get('raw_bap_kind'))

    chains = []
    for h, item in items.items():
        ordered = item.get('setItemHashes', [])
        # Sets also describe non-quest collections. Require every member's
        # explicit backlink to identify a questline, not just itemType/name.
        if h not in by_hash or not ordered or not all(
                items.get(s, {}).get('questlineItemHash') == h for s in ordered):
            continue
        chains.append(dict(**identity(h), steps=[dict(**identity(s),
            successor_hash=ordered[i+1] if i+1 < len(ordered) else None)
            for i, s in enumerate(ordered)]))
    rewards = [dict(**identity(h), values=d.get('values', {}),
                    reward_item_hash=d.get('rewardItemHash', 0))
               for h, d in items.items() if h in by_hash and
               (d.get('itemType') in (4, 12) or any(c['public_hash'] == h for c in chains))]
    checks, seen_tags = [], {}
    for root in row_dirs:
        for path in sorted(root.glob('*_ref-80801806*.bin')):
            tag = int(path.name.split('_')[0], 16)
            if tag not in by_tag:
                continue
            data = path.read_bytes()
            digest = hashlib.sha256(data).hexdigest()
            if tag in seen_tags:
                if seen_tags[tag] != digest:
                    raise ValueError(f'{path}: conflicting extracts for one active tag')
                continue
            seen_tags[tag] = digest
            decoded = decode_package(data)
            h = by_tag[tag]['public_hash']
            if decoded['public_hash'] != h:
                raise ValueError(f'{path}: active identity mismatch; check patch generation')
            item = items.get(h)
            if item is None:
                continue
            values = {}
            for r in decoded['rewards']:
                reward_hash = by_kind[r['raw_kind']]['public_hash']
                values[str(reward_hash)] = r['amount']
                r.update(identity(reward_hash))
            if values != item.get('values', {}):
                raise ValueError(f'{path}: package/manifest reward values disagree')
            if decoded['steps'] is not None:
                hashes = [by_kind[s['raw_kind']]['public_hash'] for s in decoded['steps']]
                if hashes != item.get('setItemHashes', []):
                    raise ValueError(f'{path}: package/manifest quest order disagrees')
            checks.append(dict(**identity(h), definition_tag=tag,
                row_sha256=digest, decoded=decoded,
                package_matches_manifest=True))
    return dict(manifest_sha256=hashlib.sha256(manifest.read_bytes()).hexdigest(),
                kind_table_sha256=hashlib.sha256(kind_table.read_bytes()).hexdigest(),
                scope='Declared step order and advertised reward metadata; no eligibility, turn-in, history-index, or random-loot policy inferred.',
                chains=chains, rewards=rewards, package_checks=checks)


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--manifest', required=True, type=Path)
    p.add_argument('--kind-table', required=True, type=Path)
    p.add_argument('--rows', action='append', default=[], type=Path)
    p.add_argument('--output', required=True, type=Path)
    a = p.parse_args()
    result = analyze(a.manifest, a.kind_table, a.rows)
    a.output.parent.mkdir(parents=True, exist_ok=True)
    a.output.write_text(json.dumps(result, indent=2)+'\n')
    print(json.dumps(dict(chains=len(result['chains']), rewards=len(result['rewards']),
                          package_checks=len(result['package_checks']))))


if __name__ == '__main__':
    main()
