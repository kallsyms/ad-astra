#!/usr/bin/env python3
"""Join native quest objective selectors to the existing public objective catalog.

The 1.24 inventory component at root+0x28 is 80801a06. Its array of
808019c3 records contains an objective value selector (s16), reserved u16,
and u32 parameter. These selectors are distinct from the objective-definition
references in the component at root+0x10. Export the installed value selectors,
not captured player counters. The native journal resolves the installed
definition/selector list and reads positional runtime root.6 values; the
consumer of the transmitted root.5 vector remains unresolved.
"""
import argparse
import hashlib
import struct
from pathlib import Path

from analyze_quest_definition_rows import kind_table_hits_by_row_tag
from json_artifact import read_json, write_json


def selectors(data):
    u32 = lambda at: struct.unpack_from(">I", data, at)[0]
    component = 0x28 + u32(0x28)
    assert u32(0x28) and u32(component - 4) == 0x80801A06
    count = u32(component)
    array = component + 4 + u32(component + 4)
    assert 0 < count <= 8 and u32(array - 4) == 0x80800184
    assert u32(array) == count and u32(array + 4) == 0x808019C3
    values = [struct.unpack_from(">h", data, array + 16 + n * 8)[0] for n in range(count)]
    assert all(v >= 0 for v in values) and len(set(values)) == count
    return values


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--catalog", type=Path, required=True)
    p.add_argument("--kind-table", type=Path, required=True)
    p.add_argument("--rows", type=Path, required=True)
    p.add_argument("--output", type=Path, required=True)
    args = p.parse_args()
    catalog = read_json(args.catalog)
    assert hashlib.sha256(args.kind_table.read_bytes()).hexdigest() == catalog["kind_table_sha256"]
    by_kind = {h.compact_kind: (tag, h.public_hash)
               for tag, rows in kind_table_hits_by_row_tag(args.kind_table).items() for h in rows}
    sources = {}
    for quest in catalog["quests"]:
        tag, public_hash = by_kind[quest["raw_kind"]]
        assert public_hash == quest["public_hash"]
        paths = list(args.rows.glob(f"{tag:08x}_ref-80801806_*.bin"))
        assert len(paths) == 1, f"missing/ambiguous row {tag:08x}"
        data = paths[0].read_bytes()
        assert struct.unpack_from(">I", data, 0x30)[0] == public_hash, "wrong package generation"
        indices = selectors(data)
        assert len(indices) == len(quest["objectives"]), "package/API objective count differs"
        for objective, index in zip(quest["objectives"], indices):
            objective["selector"] = index
        sources[paths[0].name] = hashlib.sha256(data).hexdigest()
    catalog["selector_sources"] = sources
    write_json(args.output, catalog, indent=2)
    print(f"{len(catalog['quests'])} quest/bounty definitions mapped")


if __name__ == "__main__":
    main()
