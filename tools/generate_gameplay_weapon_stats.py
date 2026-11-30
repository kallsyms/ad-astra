#!/usr/bin/env python3
"""Extract raw gameplay weapon stats from the coherent active PS3 package view.

80801806 component0x20 -> 8080178b -> counted 8080190c array. These raw
inputs differ from public display bars/magazine counts; do not invert API bars.
"""
import argparse
import hashlib
from pathlib import Path

from analyze_quest_rules import component, u32
from find_package_showcase_candidates import parse_active_kind_table, load_inventory_definitions
from json_artifact import write_json


def weapon_stats(data):
    if u32(data, 0) != len(data):
        raise ValueError('invalid item size')
    at = component(data, 0x20, 0x8080178b)
    if at is None:
        return []
    count = u32(data, at)
    array = at + 4 + u32(data, at + 4)
    if count > 32 or (u32(data, array - 4), u32(data, array), u32(data, array + 4),
                      u32(data, array + 8), u32(data, array + 12)) != (0x80800184, count, 0x8080190c, 0, 0):
        raise ValueError('invalid stat array')
    out = []
    for i in range(count):
        key = u32(data, array + 16 + i * 8)
        value = u32(data, array + 20 + i * 8)
        if key & 0xffffff or key >> 24 > 127 or value > 0x7fffffff:
            raise ValueError('unsupported stat encoding')
        out.append({'index': key >> 24, 'value': value})
    if len({x['index'] for x in out}) != count:
        raise ValueError('duplicate stat')
    return sorted(out, key=lambda x: x['index'])


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--kind-table', type=Path, required=True)
    p.add_argument('--manifest', type=Path, required=True)
    p.add_argument('--rows', type=Path, required=True)
    p.add_argument('--output', type=Path, required=True)
    a = p.parse_args()
    manifest = load_inventory_definitions(a.manifest)
    out = []
    for kind in parse_active_kind_table(a.kind_table):
        if manifest.get(kind['public_hash'], {}).get('itemType') != 3:
            continue
        paths = list(a.rows.glob(f"{kind['definition_tag']:08x}_ref-80801806_*.bin"))
        if len(paths) != 1:
            raise ValueError(f"missing active weapon {kind['raw_bap_kind']:04x}")
        data = paths[0].read_bytes()
        if u32(data, 0x30) != kind['public_hash']:
            raise ValueError(f'{paths[0]}: mismatched active package view')
        out.append(dict(rawKind=kind['raw_bap_kind'], stats=weapon_stats(data),
                        definitionTag=kind['definition_tag'], sha256=hashlib.sha256(data).hexdigest()))
    write_json(a.output, dict(weapons=out, kindTableSHA256=hashlib.sha256(a.kind_table.read_bytes()).hexdigest()), separators=(',', ':'))
    print(f'{len(out)} active weapon definitions')


if __name__ == '__main__':
    main()
