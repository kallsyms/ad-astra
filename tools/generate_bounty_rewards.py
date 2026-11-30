#!/usr/bin/env python3
"""Generate bounty reward declarations from active extracted package definitions.

Requires every active manifest bounty's matching package row. Values come from
80801908, with the manifest providing names/type and an independent value check.
No history indices, redemption eligibility or zero-value semantics are guessed.
"""
import argparse
import hashlib
from pathlib import Path

from analyze_quest_rules import decode_package
from find_package_showcase_candidates import parse_active_kind_table, load_inventory_definitions
from json_artifact import write_json


def generate(manifest, kind_table, rows_dir):
    kinds = parse_active_kind_table(kind_table)
    by_kind = {r['raw_bap_kind']: r for r in kinds}
    items = load_inventory_definitions(manifest)
    records = []
    for row in kinds:
        item = items.get(row['public_hash'], {})
        if item.get('itemType') != 4:
            continue
        paths = list(rows_dir.glob(f"{row['definition_tag']:08x}_ref-80801806*.bin"))
        if len(paths) != 1:
            raise ValueError(f"expected one active bounty row for {row['raw_bap_kind']:04x}")
        data = paths[0].read_bytes()
        decoded = decode_package(data)
        if decoded['public_hash'] != row['public_hash']:
            raise ValueError(f'{paths[0]}: active identity mismatch')
        rewards = []
        for reward in decoded['rewards']:
            target = by_kind[reward['raw_kind']]
            if reward['amount'] > 0x7fffffff:
                raise ValueError('reward value exceeds signed wire range')
            rewards.append(dict(raw_kind=reward['raw_kind'], hash=target['public_hash'],
                                amount=reward['amount']))
        if {str(r['hash']): r['amount'] for r in rewards} != item.get('values', {}):
            raise ValueError(f'{paths[0]}: package/manifest reward mismatch')
        if len({r['hash'] for r in rewards}) != len(rewards):
            raise ValueError('duplicate reward identity')
        records.append(dict(raw_kind=row['raw_bap_kind'], public_hash=row['public_hash'],
            name=item['itemName'], definition_tag=row['definition_tag'],
            row_sha256=hashlib.sha256(data).hexdigest(), rewards=rewards))
    return dict(schema='80801908', kind_table_sha256=hashlib.sha256(kind_table.read_bytes()).hexdigest(),
                manifest_sha256=hashlib.sha256(manifest.read_bytes()).hexdigest(), bounties=records)


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--manifest', required=True, type=Path)
    p.add_argument('--kind-table', required=True, type=Path)
    p.add_argument('--rows', required=True, type=Path)
    p.add_argument('--output', required=True, type=Path)
    a = p.parse_args()
    catalog = generate(a.manifest, a.kind_table, a.rows)
    write_json(a.output, catalog, indent=2)
    print(f"generated {len(catalog['bounties'])} package-validated bounty definitions")


if __name__ == '__main__':
    main()
