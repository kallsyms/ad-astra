#!/usr/bin/env python3
"""Summarize selected-account server bursts before client branch requests."""

from __future__ import annotations

import argparse
from dataclasses import dataclass
from pathlib import Path
import sys

SCRIPT_DIR = Path(__file__).resolve().parent
if str(SCRIPT_DIR) not in sys.path:
    sys.path.insert(0, str(SCRIPT_DIR))

from analyze_selected_account_state_rows import (  # noqa: E402
    DEFAULT_KIND05_TABLE_VA,
    ElfLookup,
    StateRow,
    compact_kind05_lookup_label,
    kind05_lookup_key,
    load_elf_lookup,
    parse_int,
    sha8,
)
from diff_bap_capture import Frame, frame_clock, load_frames, parse_time_hms, selected_account_envelope  # noqa: E402


@dataclass(frozen=True)
class Burst:
    conn: int
    rows: tuple[StateRow, ...]
    next_client: Frame


def iter_jsonl_paths(paths: list[Path], traffic_roots: list[Path]) -> list[Path]:
    out: list[Path] = []
    seen: set[Path] = set()
    for path in paths:
        children = sorted(path.rglob("decrypted_bap.jsonl")) if path.is_dir() else [path]
        for child in children:
            if child not in seen:
                seen.add(child)
                out.append(child)
    for root in traffic_roots:
        for child in sorted(root.rglob("decrypted_bap.jsonl")):
            if child not in seen:
                seen.add(child)
                out.append(child)
    return out


def branch_suffix(body: bytes) -> str:
    return body[-12:].hex() if len(body) >= 12 else body.hex()


def branch_text(frame: Frame) -> str:
    env = selected_account_envelope(frame)
    if env is None:
        return "not-selected-account"
    return (
        f"kind=0x{env.kind:02x}:len={len(env.body)}:"
        f"trailer={env.trailer.hex() or '-'}:suffix={branch_suffix(env.body)}"
    )


def collect_bursts(frames: list[Frame]) -> list[Burst]:
    pending: dict[int, list[StateRow]] = {}
    bursts: list[Burst] = []
    for frame in frames:
        if frame.id not in (0x08, 0x09):
            continue
        env = selected_account_envelope(frame)
        if env is None:
            continue
        if frame.direction == "server_to_client":
            pending.setdefault(frame.conn_index, []).append(
                StateRow(frame=frame, kind=env.kind, body=env.body)
            )
            continue
        rows = tuple(pending.get(frame.conn_index, []))
        if rows:
            bursts.append(Burst(conn=frame.conn_index, rows=rows, next_client=frame))
        pending[frame.conn_index] = []
    return bursts


def action_vector_phase(row: StateRow, lookup_offset: int) -> str:
    decoded = kind05_lookup_key(row.body, lookup_offset)
    if decoded is None:
        return "-"
    _raw, _group, index, _table_offset = decoded
    if index != 0x82 or len(row.body) <= lookup_offset + 4:
        return "-"
    byte0 = row.body[lookup_offset + 4]
    byte2d = row.body[0x2D] if len(row.body) > 0x2D else 0
    tail16 = int.from_bytes(row.body[-2:], "big") if len(row.body) >= 2 else 0
    return f"phase={byte0 >> 6}:b0=0x{byte0:02x}:b2d_hi=0x{byte2d >> 4:x}:tail16=0x{tail16:04x}"


def row_summary(row: StateRow, elf: ElfLookup | None, table_va: int, lookup_offset: int) -> str:
    label = f"k0x{row.kind:02x}/len{len(row.body)}/sha{sha8(row.body)}"
    if row.kind == 0x05 and len(row.body) >= lookup_offset + 4:
        lookup = compact_kind05_lookup_label(row.body, elf, table_va, lookup_offset)
        phase = action_vector_phase(row, lookup_offset)
        if phase != "-":
            lookup += ":" + phase
        return label + "/" + lookup
    return label


def burst_contains_lookup_low(burst: Burst, lows: set[int], lookup_offset: int) -> bool:
    if not lows:
        return True
    for row in burst.rows:
        if row.kind != 0x05:
            continue
        decoded = kind05_lookup_key(row.body, lookup_offset)
        if decoded is not None and decoded[2] in lows:
            return True
    return False


def burst_in_time_window(burst: Burst, start_ts: float | None, end_ts: float | None) -> bool:
    ts = burst.rows[0].frame.frame_ts if burst.rows else burst.next_client.frame_ts
    if ts is None:
        return True
    if start_ts is not None and ts < start_ts:
        return False
    if end_ts is not None and ts > end_ts:
        return False
    return True


def print_burst(path: Path, burst: Burst, elf: ElfLookup | None, args: argparse.Namespace) -> None:
    first = burst.rows[0].frame
    last = burst.rows[-1].frame
    delta_ms = "-"
    if first.frame_ts is not None and burst.next_client.frame_ts is not None:
        delta_ms = f"{(burst.next_client.frame_ts - first.frame_ts) * 1000:.1f}"
    rows = " | ".join(
        row_summary(row, elf, args.kind05_table_va, args.lookup_offset)
        for row in burst.rows
    )
    print(
        f"{path} conn={burst.conn} rows={len(burst.rows)} "
        f"first={frame_clock(first)}/fo{first.frame_order}/ctx{first.context} "
        f"last={frame_clock(last)}/fo{last.frame_order}/ctx{last.context} "
        f"next=fo{burst.next_client.frame_order}/ctx{burst.next_client.context}/+{delta_ms}ms/"
        f"{branch_text(burst.next_client)}"
    )
    print(f"  seq={rows}")


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("jsonl", nargs="*", type=Path)
    parser.add_argument("--traffic-root", action="append", type=Path, default=[])
    parser.add_argument("--start")
    parser.add_argument("--end")
    parser.add_argument("--lookup-low", action="append", type=parse_int, default=[])
    parser.add_argument("--branch-kind", action="append", type=parse_int, default=[])
    parser.add_argument("--only-nonempty", action="store_true")
    parser.add_argument("--elf", type=Path)
    parser.add_argument("--kind05-table-va", type=parse_int, default=DEFAULT_KIND05_TABLE_VA)
    parser.add_argument("--lookup-offset", type=parse_int, default=0x24)
    args = parser.parse_args()

    paths = iter_jsonl_paths(args.jsonl, args.traffic_root)
    if not paths:
        parser.error("provide at least one jsonl path/directory or --traffic-root")
    elf = load_elf_lookup(args.elf)
    lookup_lows = {value & 0x1FFF for value in args.lookup_low}
    branch_kinds = {value & 0xFF for value in args.branch_kind}

    total = 0
    printed = 0
    for path in paths:
        frames = load_frames(path)
        start_ts = parse_time_hms(args.start, frames) if args.start else None
        end_ts = parse_time_hms(args.end, frames) if args.end else None
        bursts = [
            burst
            for burst in collect_bursts(frames)
            if burst_in_time_window(burst, start_ts, end_ts)
            and burst_contains_lookup_low(burst, lookup_lows, args.lookup_offset)
            and (
                not branch_kinds
                or (
                    (env := selected_account_envelope(burst.next_client)) is not None
                    and env.kind in branch_kinds
                )
            )
        ]
        total += len(bursts)
        if not bursts and args.only_nonempty:
            continue
        print(f"{path}: bursts={len(bursts)}")
        for burst in bursts:
            print_burst(path, burst, elf, args)
            printed += 1
    if len(paths) > 1:
        print(f"TOTAL bursts={total} printed={printed}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
