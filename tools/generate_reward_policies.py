#!/usr/bin/env python3
"""Compile researched reward policies against the active PS3 item catalog.

Historical mission XP is an explicit preservation fallback. Never convert a
zero-valued reward declaration into an item or reputation quantity.
"""
import argparse
import gzip
import json
import sqlite3
import struct
import hashlib
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent


def load_json_maybe_gz(path):
    if path.suffix == '.gz':
        with gzip.open(path, 'rt', encoding='utf-8') as f:
            return json.load(f)
    gz_path = path.with_suffix(path.suffix + '.gz')
    if not path.exists() and gz_path.exists():
        with gzip.open(gz_path, 'rt', encoding='utf-8') as f:
            return json.load(f)
    return json.loads(path.read_text())


def generate(manifest, vendor_table, vendor_rows):
    evidence = json.loads((ROOT / 'notes/generated/quest-reward-web-evidence.json').read_text())
    items = {i['itemHash']: i for i in load_json_maybe_gz(ROOT / 'v2/internal/investment/api_items.json.gz')['items']}
    chains = json.loads((ROOT / 'captures/ps3/analysis/20260912-quest-rules/catalog.json').read_text())['chains']
    story = json.loads((ROOT / 'v2/internal/investment/story_rewards.json').read_text())
    with sqlite3.connect(f'file:{manifest}?mode=ro', uri=True) as db:
        vendors = {v['hash']: v for row, in db.execute('SELECT json FROM DestinyVendorDefinition') if (v := json.loads(row))}
    policies = dict(version=1, activities=[], steps=[], chains=chains)

    def award(h, quantity=1):
        i = items[h]
        return dict(hash=h, rawKind=i['rawBAPKind'], quantity=quantity)

    def pool(vendor, category):
        return [dict(**award(s['itemHash'], s['quantityPurchased']), costs=[award(c['itemHash'], c['quantity']) for c in s['currencies']]) for s in vendors[vendor]['sales'] if s['categoryIndex'] == category]

    # Name ambiguity is resolved using the vendor's actual, inventory-bearing
    # offer (Royal Amethyst), not one of the identically named display tokens.
    fixed = {
        1754795751: [3656150983],
        1655273676: [1428782718],
        1754795748: [713097484, 1428782718, 3656150982],
        1655273679: [142694124],
        861627836: [2609120348],
        3369699106: [2989526609],
    }
    choices = {3339677238: (174528503, 46), 3891917281: (3003633346, 35),
               3369699106: (1990950, 38), 573162233: (3746647075, 17)}
    for record in evidence['records']:
        if record['type'] == 'legacy-mission-report':
            normal = next(a for a in story['activities'] if a['name'] == record['mission'])
            kind = re.sub(r"[^a-z0-9]+", '-', record['mission'].lower().removeprefix('the ').replace("'", '')).strip('-')
            policies['activities'].append(dict(activityHash=normal['hash'], kind=kind, name=record['mission'],
                xp=3500 if record['mission'] == 'The Dark Within' else record['reportedNormalXP'],
                basis='hardware-capture' if record['mission'] == 'The Dark Within' else 'historical-guide-fallback',
                sources=record['sources']))
            continue
        h = record['step']['hash']
        step = dict(stepHash=h, rawKind=record['step']['rawKind'], questHash=record['quest']['hash'],
                    name=record['step']['name'], sources=record['sources'])
        if record['type'] == 'quest-currency-report':
            step['marks'] = record['reportedQuantity']
        else:
            step['vendorTurnIn'] = True
            step['items'] = [award(i) for i in fixed.get(h, [])]
            if h in choices:
                vendor, category = choices[h]
                step['choices'] = pool(vendor, category)
                step['vendorHash'] = vendor
        policies['steps'].append(step)
    objective_defs = {q['raw_kind']: q for q in json.loads((ROOT / 'v2/internal/investment/quest_objectives.json').read_text())['quests']}
    table = vendor_table.read_bytes()
    vendor_indices = {struct.unpack_from('>I', table, 32 + 12*i)[0]: i for i in range(struct.unpack_from('>I', table, 4)[0])}
    for policy in policies['steps']:
        if not policy.get('vendorTurnIn'):
            continue
        selectors = {o['selector'] for o in objective_defs[policy['rawKind']]['objectives']}
        bindings = []
        for path in sorted(vendor_rows.glob('*_ref-8080171c*.bin')):
            data = path.read_bytes()
            u32 = lambda offset: struct.unpack_from('>I', data, offset)[0]
            vendor_hash = u32(4)
            events = 0x28 + u32(0x28)
            assert u32(events + 4) == 0x80801977
            sales = 0x20 + u32(0x20)
            assert u32(sales + 4) == 0x808016df
            for index in range(u32(events)):
                event = events + 16 + 20*index
                condition = event + 4 + u32(event + 4)
                assert u32(condition + 4) == 0x80801776
                operands = {u32(condition+20+8*j) for j in range(u32(condition)) if data[condition+16+8*j] == 10}
                if not selectors.issubset(operands):
                    continue
                actions = event + 12 + u32(event + 12)
                assert u32(actions + 4) == 0x808019c1 and u32(actions) == 1
                category = u32(event + 16)
                candidates = [(-1, 0)] if category == 0xffffffff else []
                permitted = {r['hash'] for r in policy.get('choices', []) or policy.get('items', [])}
                by_kind = {i['rawBAPKind']: i for i in items.values()}
                for sale_index in range(u32(sales)):
                    sale = sales + 16 + sale_index*84
                    if data[sale+52] != category:
                        continue
                    raw_kind = struct.unpack_from('>H', data, sale+40)[0] | 0x8000
                    item = by_kind.get(raw_kind)
                    if item and item['itemHash'] in permitted:
                        for reward in policy.get('choices', []) + policy.get('items', []):
                            if reward['hash'] == item['itemHash']:
                                reward['itemLevel'] = u32(sale+20)
                        candidates.append((sale_index, item['itemHash'] if policy.get('choices') else 0))
                for sale_index, choice in candidates:
                    bindings.append(dict(vendorIndex=vendor_indices[vendor_hash], eventIndex=index,
                        actionIndex=0, saleIndex=sale_index, choiceHash=choice,
                        completionFlag=struct.unpack_from('>H', data, actions+26)[0],
                        packageTag=int(path.name[:8],16), packageSHA256=hashlib.sha256(data).hexdigest()))
        policy['vendorBindings'] = bindings
        if not bindings:
            raise ValueError(f"No native vendor event for {policy['name']} {policy['rawKind']}")
    policies['chains'] = [c for c in chains if c['public_hash'] in {p['questHash'] for p in policies['steps']}]
    return policies


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--manifest', type=Path, required=True)
    p.add_argument('--vendor-table', type=Path, required=True)
    p.add_argument('--vendor-rows', type=Path, required=True)
    p.add_argument('--output', type=Path, default=ROOT / 'v2/internal/investment/reward_policies.json')
    args = p.parse_args()
    result = generate(args.manifest, args.vendor_table, args.vendor_rows)
    args.output.write_text(json.dumps(result, indent=2) + '\n')
    print({k: len(result[k]) for k in ('activities', 'steps', 'chains')})


if __name__ == '__main__':
    main()
