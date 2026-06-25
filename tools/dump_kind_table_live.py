#!/usr/bin/env python3
"""Dump the live active investment kind table (0x80a5f241) from RPCS3 memory.

Mechanism (from EBOOT.1.24.elf RE, 2026-06-25): the investment kind-table
resolver `FUN_001d0b68` resolves the active manager root (0x80a58000), reads
table tag 0x80a5f241 at root+0x144, resolves it through the global package
manager, and caches the loaded buffer pointer at global `DAT_01a208b8`,
returning `DAT_01a208b8 + 4`. The buffer layout matches the package-extracted
row:

    +0x00 u32 total size
    +0x04 u32 entry count
    +0x08 .. header
    +0x20 entries: 12 bytes each = (public_hash, 0, investment_def_row_tag)
          raw BAP kind = entry_index | 0x8000

`DAT_01a208b8` is 0 until the client first resolves an item kind (i.e. the
character/inventory/item-card UI has loaded). At the title/Tower screen it is
0; open the character screen first. This live buffer is byte-identical to
package row 0x80a5f241 from ps3_investment_globals_012f_4, so it covers high
indices (the 0x98xx quest steps / Black Garden) where the stale 0x80a5f178
extract stops short.

Usage:
    dump_kind_table_live.py [--port 28012] [--out kind_table_live.bin] \
        [--lookup 0x972c 0x98ba ...]
"""

from __future__ import annotations

import argparse
from pathlib import Path
import sys

sys.path.insert(0, str(Path(__file__).resolve().parent))
from rpcs3ctl import PineClient  # noqa: E402

KIND_TABLE_CACHE_DAT = 0x01A208B8  # FUN_001d0b68 cache of the resolved buffer
ENTRY_BASE = 0x20
ENTRY_STRIDE = 12


def parse_int(text: str) -> int:
    return int(text, 0)


def r32(client: PineClient, addr: int) -> int | None:
    try:
        return client.read("read32", addr)
    except Exception:
        return None


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--port", type=parse_int, default=28012)
    ap.add_argument("--out", type=Path, default=None, help="write the raw buffer to this .bin")
    ap.add_argument("--lookup", type=parse_int, nargs="*", default=[], help="raw compact kinds to resolve")
    args = ap.parse_args()

    client = PineClient(args.port, timeout=3.0)
    buf = r32(client, KIND_TABLE_CACHE_DAT)
    print(f"DAT_01a208b8 = {buf:#010x}" if buf is not None else "DAT_01a208b8 read failed")
    if not buf or not (0x10000000 <= buf <= 0x80000000):
        print("kind table not resolved yet (0/invalid). Open the character/inventory")
        print("screen in the running client, then re-run. See module docstring.")
        return 1

    size = r32(client, buf)
    count = r32(client, buf + 4)
    print(f"buffer size={size:#x} count={count:#x} ({count} entries; max raw kind 0x{(count - 1) | 0x8000:x})")

    if args.out:
        data = bytearray()
        total = ENTRY_BASE + count * ENTRY_STRIDE
        for off in range(0, total, 4):
            w = r32(client, buf + off)
            data += (w if w is not None else 0).to_bytes(4, "big")
        args.out.write_bytes(bytes(data))
        print(f"wrote {len(data)} bytes -> {args.out}")

    for raw in args.lookup:
        idx = raw & 0x7FFF
        if idx >= count:
            print(f"  raw={raw:#06x} idx={idx:#x} OUT OF RANGE (count={count:#x})")
            continue
        off = buf + ENTRY_BASE + idx * ENTRY_STRIDE
        ph = r32(client, off)
        df = r32(client, off + 8)
        print(f"  raw={raw:#06x} idx={idx:#06x} public_hash={ph:#010x} def_row={df:#010x}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
