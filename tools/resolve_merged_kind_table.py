#!/usr/bin/env python3
"""Static resolver for the runtime-merged investment kind table.

Background (see progress_logs/2026-06-24-quest-character-load-encoding.md):
the BAP character-load snapshot encodes each active item/quest as a compact
kind. The client resolves it through the investment kind table: investment
manager root 0x80a58000 -> tag at root+0x144 = 0x80a5f241 -> index that table
by the decoded index (raw wire kind = decoded_index | 0x8000). Each 12-byte
entry is
(public_hash u32, 0, investment_def_row_tag u32).

The active 0x199d (6557-entry) WIRE-ordered body is stored directly in the
package set as tag 0x80a5f241 in ps3_investment_globals_012f_4. The live RSP
dump at DAT_01a208b8 is byte-identical to that package row for this content
version. The old 0x80a5f178 row in ps3_investment_globals_012f_5 has only
0x187e entries; comparing against it is the source of the apparent quest-region
offset. Some active third-word handles resolve only when inspecting lower patch
variants for their package id, so tiger-pkg's latest-only package index can
still make valid runtime material look absent.

Subcommands:
  resolve  --table T.bin --kind 0x972c [0x98ba ...]   raw kind -> public/def
  diff     --table T.bin --package P.bin              characterize build vs pkg
  validate --table T.bin                              check known anchors
"""

from __future__ import annotations

import argparse
import struct
import sys
from pathlib import Path

TOOLS_DIR = Path(__file__).resolve().parent
sys.path.insert(0, str(TOOLS_DIR))
from item_kind_catalog import detect_kind_table_row  # noqa: E402

# (raw kind -> public hash) anchors proven by UI/packet/manifest.
ITEM_ANCHORS = {0x8E0E: 0x1CBA8A98, 0x8825: 0x4BF4BE3F}
QUEST_ANCHORS = {  # from .d1/quest-analysis/june16-quest-RESOLVED-names
    0x975B: (0x170AC85D, "Retrieve Your Ship"),
    0x9773: (0x04C9D6F2, "Early Days"),
    0x972C: (0x62C1FCA6, "Complete a Bounty"),
    0x9775: (0x80BD66E5, "Front Lines"),
    0x97C2: (0x96F3548A, "Slay Enemies"),
    0x9887: (0xE878A5CA, "A Lay of the Land"),
    0x98B5: (0x311C2F0A, "Restoration"),
    0x98BA: (0x311C2F0E, "The Last Array"),
    0x98C1: (0x986EE4A3, "The Dark Beyond"),
    0x98F3: (0x71D1AEDA, "Staking a Claim"),
}


def parse_table(path: Path):
    data = path.read_bytes()
    row_base, count, entries_start = detect_kind_table_row(data)
    entries = []
    for i in range(count):
        o = entries_start + i * 12
        public, mid, deftag = struct.unpack(">III", data[o : o + 12])
        entries.append((public, mid, deftag))
    return count, entries


def decoded_index(raw_kind: int) -> int:
    return raw_kind & 0x7FFF


def is_complete(entries) -> tuple[bool, int, int]:
    """A complete dump has the quest region populated. Probe slot 0x172c."""
    nonzero = sum(1 for p, _, _ in entries if p != 0)
    slot = entries[0x172C][0] if len(entries) > 0x172C else 0
    return (slot != 0), nonzero, slot


def cmd_resolve(args):
    count, entries = parse_table(Path(args.table))
    ok, nonzero, slot = is_complete(entries)
    print(f"# table count={count}(0x{count:x}) nonzero={nonzero} "
          f"quest_slot_0x172c=0x{slot:08x} {'COMPLETE' if ok else 'PARTIAL!'}")
    for raw in args.kind:
        idx = decoded_index(raw)
        if idx >= count:
            print(f"raw 0x{raw:x} idx 0x{idx:x}: OUT OF RANGE")
            continue
        public, mid, deftag = entries[idx]
        note = ""
        if raw in QUEST_ANCHORS and QUEST_ANCHORS[raw][0] == public:
            note = f"  ✓ {QUEST_ANCHORS[raw][1]}"
        print(f"raw 0x{raw:04x} idx 0x{idx:04x}: public=0x{public:08x} "
              f"def=0x{deftag:08x}{note}")


def cmd_validate(args):
    count, entries = parse_table(Path(args.table))
    ok, nonzero, slot = is_complete(entries)
    print(f"table count={count}(0x{count:x}) nonzero={nonzero} "
          f"{'COMPLETE' if ok else 'PARTIAL (quest region empty)'}")
    npass = nfail = 0
    for raw, public in ITEM_ANCHORS.items():
        got = entries[decoded_index(raw)][0]
        flag = "ok" if got == public else "FAIL"
        npass += got == public; nfail += got != public
        print(f"  item  0x{raw:04x}: want 0x{public:08x} got 0x{got:08x} [{flag}]")
    for raw, (public, name) in QUEST_ANCHORS.items():
        got = entries[decoded_index(raw)][0]
        flag = "ok" if got == public else "FAIL"
        npass += got == public; nfail += got != public
        print(f"  quest 0x{raw:04x}: want 0x{public:08x} got 0x{got:08x} "
              f"[{flag}] {name}")
    print(f"PASS={npass} FAIL={nfail}")
    return 0 if nfail == 0 else 1


def cmd_diff(args):
    lc, live = parse_table(Path(args.table))
    pc, pkg = parse_table(Path(args.package))
    print(f"live={lc} pkg={pc} delta={lc-pc}")
    # public -> first package index (package publics are unique per slot)
    pub_to_pkg = {}
    for i, (p, _, d) in enumerate(pkg):
        pub_to_pkg.setdefault(p, i)
    # walk live, derive shift = live_idx - pkg_idx for entries present in pkg
    shift_runs = []  # (live_start, live_end, shift)
    unset = object()
    cur_shift = unset
    run_start = None
    inserted = dropped = matched = 0
    insert_ranges = []
    insert_start = None
    for li, (p, _, d) in enumerate(live):
        if p == 0:
            continue
        pi = pub_to_pkg.get(p)
        if pi is None:
            inserted += 1
            s = None
            if insert_start is None:
                insert_start = li
        else:
            matched += 1
            s = li - pi
            if insert_start is not None:
                insert_ranges.append((insert_start, li - 1))
                insert_start = None
        if s != cur_shift:
            if cur_shift is not unset and run_start is not None:
                shift_runs.append((run_start, li - 1, cur_shift))
            cur_shift = s
            run_start = li
    if insert_start is not None:
        insert_ranges.append((insert_start, len(live) - 1))
    if cur_shift is not unset:
        shift_runs.append((run_start, len(live) - 1, cur_shift))
    live_pubs = {p for p, _, _ in live}
    dropped_ranges = []
    dropped = 0
    drop_start = None
    for pi, (p, _, _) in enumerate(pkg):
        if p not in live_pubs:
            dropped += 1
            if drop_start is None:
                drop_start = pi
        elif drop_start is not None:
            dropped_ranges.append((drop_start, pi - 1))
            drop_start = None
    if drop_start is not None:
        dropped_ranges.append((drop_start, len(pkg) - 1))

    print(f"matched={matched} inserted(live-only)={inserted} dropped(package-only)={dropped}")
    print("live-only insertion ranges:")
    for a, b in insert_ranges:
        print(
            f"  live 0x{a:04x}..0x{b:04x} ({b-a+1:5d}) "
            f"def=0x{live[a][2]:08x}..0x{live[b][2]:08x}"
        )
    print("package-only dropped ranges:")
    for a, b in dropped_ranges:
        print(
            f"  pkg  0x{a:04x}..0x{b:04x} ({b-a+1:5d}) "
            f"def=0x{pkg[a][2]:08x}..0x{pkg[b][2]:08x}"
        )
    print("shift runs (live_idx range -> shift live-pkg), shift=None means inserted:")
    for a, b, s in shift_runs:
        sd = "INSERT" if s is None else f"+{s}" if s >= 0 else str(s)
        print(f"  0x{a:04x}..0x{b:04x} ({b-a+1:5d}) shift={sd}")


def main(argv):
    ap = argparse.ArgumentParser(description=__doc__,
                                 formatter_class=argparse.RawDescriptionHelpFormatter)
    sub = ap.add_subparsers(dest="cmd", required=True)
    r = sub.add_parser("resolve"); r.add_argument("--table", required=True)
    r.add_argument("--kind", type=lambda x: int(x, 0), nargs="+", required=True)
    r.set_defaults(func=cmd_resolve)
    v = sub.add_parser("validate"); v.add_argument("--table", required=True)
    v.set_defaults(func=cmd_validate)
    d = sub.add_parser("diff"); d.add_argument("--table", required=True)
    d.add_argument("--package", required=True); d.set_defaults(func=cmd_diff)
    args = ap.parse_args(argv)
    return args.func(args) or 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv[1:]))
