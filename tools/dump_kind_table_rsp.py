#!/usr/bin/env python3
"""Dump the live investment kind table through RPCS3's GDB/RSP memory reads.

This is a fallback for `dump_kind_table_live.py` when PINE is too slow or
wedges during a full word-by-word table dump. It should be run after the client
has reached an item/inventory UI state where `DAT_01a208b8` is populated.

The script attaches to RPCS3's GDB remote stub, reads the cached buffer pointer
and the table bytes with `mADDR,LEN` packets, then optionally detaches. It does
not arm breakpoints or continue the target.
"""

from __future__ import annotations

import argparse
from pathlib import Path
import socket
import sys
import time

sys.path.insert(0, str(Path(__file__).resolve().parent))
from rpcs3_rsp_probe import Remote, RemoteClosed, Snapshot, be32, connect_with_retry  # noqa: E402

KIND_TABLE_CACHE_DAT = 0x01A208B8
ENTRY_BASE = 0x20
ENTRY_STRIDE = 12


def parse_int(text: str) -> int:
    return int(text, 0)


def read_exact_chunks(snapshot: Snapshot, addr: int, size: int, chunk_size: int) -> bytes:
    out = bytearray()
    off = 0
    while off < size:
        want = min(chunk_size, size - off)
        chunk = snapshot.mem_unchecked(addr + off, want)
        if len(chunk) != want:
            raise RuntimeError(
                f"short RSP memory read at 0x{addr + off:08x}: got {len(chunk)} want {want}"
            )
        out.extend(chunk)
        off += want
    return bytes(out)


def main(argv: list[str]) -> int:
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--host", default="127.0.0.1")
    ap.add_argument("--port", type=int, default=2345)
    ap.add_argument("--connect-deadline", type=float, default=15.0)
    ap.add_argument("--socket-timeout", type=float, default=3.0)
    ap.add_argument("--chunk-size", type=parse_int, default=0x400)
    ap.add_argument("--out", type=Path, required=True)
    ap.add_argument("--lookup", type=parse_int, nargs="*", default=[])
    ap.add_argument("--no-detach", action="store_true", help="leave the RSP connection without sending D")
    args = ap.parse_args(argv)

    remote: Remote | None = None
    try:
        remote = connect_with_retry(args.host, args.port, args.socket_timeout, args.connect_deadline)
        print(f"connected {args.host}:{args.port}")
        print(f"qSupported -> {remote.send('qSupported', timeout=args.socket_timeout)}")
        print(f"? -> {remote.send('?', timeout=args.socket_timeout)}")
        print(f"Hg0 -> {remote.send('Hg0', timeout=args.socket_timeout)}")
        snapshot = Snapshot(remote)
        ptr_data = snapshot.mem_unchecked(KIND_TABLE_CACHE_DAT, 4)
        if len(ptr_data) != 4:
            raise RuntimeError("failed to read DAT_01a208b8")
        buf = be32(ptr_data, 0)
        print(f"DAT_01a208b8 = 0x{buf:08x}")
        if not (0x10000000 <= buf <= 0x80000000):
            raise RuntimeError("kind table not resolved yet; open character/inventory UI first")

        header = read_exact_chunks(snapshot, buf, ENTRY_BASE, args.chunk_size)
        size = be32(header, 0)
        count = be32(header, 4)
        total = ENTRY_BASE + count * ENTRY_STRIDE
        print(
            f"buffer size=0x{size:x} count=0x{count:x} "
            f"({count} entries; total read 0x{total:x})"
        )
        if size and size < total:
            raise RuntimeError(f"header size 0x{size:x} is smaller than expected total 0x{total:x}")

        body = read_exact_chunks(snapshot, buf + ENTRY_BASE, count * ENTRY_STRIDE, args.chunk_size)
        data = header + body
        args.out.write_bytes(data)
        print(f"wrote {len(data)} bytes -> {args.out}")

        for raw in args.lookup:
            idx = raw & 0x7FFF
            if idx >= count:
                print(f"  raw=0x{raw:04x} idx=0x{idx:x} OUT OF RANGE")
                continue
            off = ENTRY_BASE + idx * ENTRY_STRIDE
            public = be32(data, off)
            deftag = be32(data, off + 8)
            print(f"  raw=0x{raw:04x} idx=0x{idx:04x} public_hash=0x{public:08x} def_row=0x{deftag:08x}")
        return 0
    except (RemoteClosed, socket.timeout, OSError, RuntimeError) as exc:
        print(f"error: {exc}", file=sys.stderr)
        return 1
    finally:
        if remote is not None:
            if not args.no_detach:
                try:
                    print(f"D -> {remote.send('D', timeout=1.0)}")
                except Exception as exc:
                    print(f"detach failed: {exc}", file=sys.stderr)
            remote.close()
            time.sleep(0.1)


if __name__ == "__main__":
    raise SystemExit(main(sys.argv[1:]))
