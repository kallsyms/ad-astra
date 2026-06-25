#!/usr/bin/env python3
"""Resolve character-load quest-step compact kinds to investment identity.

This operationalizes the 2026-06-24 finding that active quests in the
selected-character load snapshot are encoded exactly like inventory items:
each active quest is a quest-step *item* whose compact kind (the BAP
`0x0eb6ac38` runtime-row `root.3` field, also the selected `root.0.3.1`
entry kind) is `index | 0x8000` into the active investment kind table.

The authoritative table is the active `0x80a5f241` body cached at
`DAT_01a208b8`, not the stale `0x80a5f178`/`0x187e` extract. A complete live
dump has `0x199d` entries and is byte-identical to
`ps3_investment_globals_012f_4` tag `0x80a5f241` for this content version.
`0x80a5e1ec` is not the second quest kind table; that earlier conclusion was a
package-order vs runtime-order mix-up.

Each table entry is `(public_hash, 0, runtime_package_manager_handle)`. The
readable step NAME lives in a separate `0x80803484` display row keyed by the
public hash, not by a tag pointer, so name resolution still needs the runtime
table public hash plus a Bungie D1 manifest/display lookup.

Usage:
    resolve_quest_step_kinds.py CAPTURE.jsonl --context 2 \
        --kind-table-row .d1/runlogs/.../kind_table_live_after_inventory_rsp.bin
"""

from __future__ import annotations

import argparse
from pathlib import Path
import sys

from summarize_runtime_rows import iter_runtime_rows

TOOLS_DIR = Path(__file__).resolve().parent
sys.path.insert(0, str(TOOLS_DIR))
from item_kind_catalog import detect_kind_table_row  # noqa: E402

# Default item/quest tail sentinel: non-quest inventory rows carry this.
ITEM_TAIL_SENTINEL = 0xFFFB
KT_ENTRY_STRIDE = 12


def parse_int(text: str) -> int:
    return int(text, 0)


def load_kind_table(path: Path) -> tuple[dict[int, tuple[int, int]], int]:
    """Return {decoded_index: (public_hash, def_row_tag)} and entry count."""
    data = path.read_bytes()
    _, count, entries_start = detect_kind_table_row(data)
    table: dict[int, tuple[int, int]] = {}
    for idx in range(count):
        off = entries_start + idx * KT_ENTRY_STRIDE
        if off + KT_ENTRY_STRIDE > len(data):
            break
        public_hash = int.from_bytes(data[off : off + 4], "big")
        def_row = int.from_bytes(data[off + 8 : off + 12], "big")
        table[idx] = (public_hash, def_row)
    return table, count


def collect_quest_kinds(paths: list[Path], context: int | None, length: int) -> dict[int, list]:
    kinds: dict[int, list] = {}
    for row in iter_runtime_rows(paths, contexts=None):
        if context is not None and row.context != context:
            continue
        if length and len(row.body) != length:
            continue
        kind = row.compact_kind
        tail = row.tail_selector
        if kind is None or tail is None or tail == ITEM_TAIL_SENTINEL:
            continue
        kinds.setdefault(kind, []).append(row)
    return kinds


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("jsonl", nargs="+", type=Path, help="decrypted BAP JSONL capture(s)")
    parser.add_argument("--context", type=parse_int, default=None, help="restrict to a 0x7b context (e.g. 2 for character load)")
    parser.add_argument("--length", type=parse_int, default=155, help="runtime row body length (default 155)")
    parser.add_argument("--kind-table-row", type=Path, default=None, help="complete active 0x80a5f241/live kind-table dump")
    args = parser.parse_args()

    table: dict[int, tuple[int, int]] = {}
    max_index = -1
    if args.kind_table_row is not None:
        table, count = load_kind_table(args.kind_table_row)
        max_index = max(table) if table else -1
        print(
            f"# kind table {args.kind_table_row.name}: header_count=0x{count:x} "
            f"loaded_entries={len(table)} max_index=0x{max_index:x} (raw <= 0x{(max_index | 0x8000):x})"
        )

    quest_kinds = collect_quest_kinds(args.jsonl, args.context, args.length)
    print(f"# quest-step runtime rows (non-0x{ITEM_TAIL_SENTINEL:04x} tail): {len(quest_kinds)} distinct kinds")
    print("raw_kind  index   tail     def_handle  table          public_hash  runtime_key(s)")
    for kind in sorted(quest_kinds):
        rows = quest_kinds[kind]
        index = kind & 0x7FFF
        tails = sorted({r.tail_selector for r in rows if r.tail_selector is not None})
        tail_text = ",".join(f"0x{t:04x}" for t in tails)
        if table and index <= max_index and index in table:
            public_hash, def_row = table[index]
            owner = "0x80a5f241"
            ph_text = f"0x{public_hash:08x}"
            def_text = f"0x{def_row:08x}"
        else:
            owner = "-"
            ph_text = "-"
            def_text = "-"
        keys = " ".join(f"0x{(r.embedded_key or r.key):016x}" for r in rows[:2])
        print(
            f"0x{kind:04x}    0x{index:04x}  {tail_text:<8} {def_text:<11} {owner:<14} {ph_text:<12} {keys}"
        )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
