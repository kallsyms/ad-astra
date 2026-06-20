#!/usr/bin/env python3
"""Summarize selected-character eb4b8439 root.0.3 reference entries."""

from __future__ import annotations

import argparse
import json
from dataclasses import dataclass
from pathlib import Path
from typing import Iterable

from analyze_bap7b_capture import parse_bap7b_payload


SELECTED_TOKEN = 0xEB4B8439
SELECTED_KEY = 0x200000000EF35EC8
RUNTIME_TOKEN = 0x0EB6AC38
SELECTED_REF_SLOT_COUNT = 0x140
BIAS32 = 0x80000000
BIAS16 = 0x8000


@dataclass(frozen=True)
class SelectedRefEntry:
    slot: int
    kind: int | None
    key: int | None
    meta: tuple[int | None, int | None, int | None]
    start_bit: int
    end_bit: int


@dataclass(frozen=True)
class RawSelectedRefHit:
    bit: int
    kind: int
    key: int
    meta: tuple[int | None, int | None, int | None]
    end_bit: int
    kind_present: int
    key_present: int


class BitReader:
    def __init__(self, data: bytes) -> None:
        self.data = data
        self.nbit = 0

    def remaining(self) -> int:
        return len(self.data) * 8 - self.nbit

    def read_bit(self) -> int:
        if self.remaining() <= 0:
            raise EOFError(f"bitstream exhausted at bit 0x{self.nbit:x}")
        value = (self.data[self.nbit // 8] >> (7 - self.nbit % 8)) & 1
        self.nbit += 1
        return value

    def read_uint(self, width: int) -> int:
        value = 0
        for _ in range(width):
            value = (value << 1) | self.read_bit()
        return value


def parse_int(text: str) -> int:
    return int(text, 0)


def expand_jsonl_inputs(paths: list[Path]) -> list[Path]:
    expanded: list[Path] = []
    for path in paths:
        if path.is_dir():
            expanded.extend(sorted(path.rglob("decrypted_bap.jsonl")))
        else:
            expanded.append(path)
    return expanded


def read_msb_uint_at(data: bytes, bit: int, width: int) -> int:
    value = 0
    for offset in range(width):
        pos = bit + offset
        value = (value << 1) | ((data[pos // 8] >> (7 - pos % 8)) & 1)
    return value


def read_optional_msb_at(data: bytes, bit: int, width: int, bias: int = 0) -> tuple[int | None, int]:
    if bit >= len(data) * 8:
        return None, bit
    present = read_msb_uint_at(data, bit, 1)
    bit += 1
    if present == 0:
        return None, bit
    if bit + width > len(data) * 8:
        return None, bit
    return read_msb_uint_at(data, bit, width) - bias, bit + width


def parse_optional(reader: BitReader, width: int) -> int | None:
    if reader.read_bit() == 0:
        return None
    return reader.read_uint(width)


def parse_selected_refs(body: bytes) -> tuple[int | None, list[SelectedRefEntry], int]:
    reader = BitReader(body)

    # 0x80801743 wraps 0x80801714 directly. Fields root.0.0..2 precede the
    # selected-reference block at root.0.3.
    for _ in range(3):
        if reader.read_bit() != 0:
            raise ValueError("body has fields before root.0.3; use full schema decoder")
    if reader.read_bit() == 0:
        return None, [], reader.nbit

    count: int | None = None
    if reader.read_bit() != 0:
        count = reader.read_uint(32) - BIAS32

    entries: list[SelectedRefEntry] = []
    if reader.read_bit() == 0:
        return count, entries, reader.nbit

    for slot in range(SELECTED_REF_SLOT_COUNT):
        start_bit = reader.nbit
        raw_kind = parse_optional(reader, 16)
        key = parse_optional(reader, 64)
        raw_meta = tuple(parse_optional(reader, 32) for _ in range(3))
        meta = tuple(None if value is None else value - BIAS32 for value in raw_meta)
        if raw_kind is not None or key is not None or any(value is not None for value in meta):
            entries.append(
                SelectedRefEntry(
                    slot=slot,
                    kind=raw_kind,
                    key=key,
                    meta=meta,
                    start_bit=start_bit,
                    end_bit=reader.nbit,
                )
            )

    return count, entries, reader.nbit


def iter_resource_children(path: Path, contexts: set[int] | None) -> Iterable[tuple[int, int, int, int, bytes]]:
    with path.open("r", encoding="utf-8") as infile:
        for line_no, line in enumerate(infile, 1):
            if not line.strip():
                continue
            doc = json.loads(line)
            if doc.get("kind") != "bap_frame" or int(doc.get("id", -1)) != 0x7B:
                continue
            context = int(doc.get("context", -1))
            if contexts is not None and context not in contexts:
                continue
            payload_hex = doc.get("payload_hex")
            if not isinstance(payload_hex, str):
                continue
            try:
                parents = parse_bap7b_payload(doc, bytes.fromhex(payload_hex))
            except ValueError as exc:
                raise ValueError(f"{path}:{line_no}: {exc}") from exc
            for parent in parents:
                for child in parent.children:
                    yield context, parent.sequence, child.token, child.key, child.payload


def iter_selected_bodies(path: Path, contexts: set[int] | None) -> Iterable[tuple[int, int, bytes]]:
    for context, sequence, token, key, payload in iter_resource_children(path, contexts):
        if token == SELECTED_TOKEN and key == SELECTED_KEY:
            yield context, sequence, payload


def collect_runtime_key_contexts(path: Path) -> dict[int, list[tuple[int, int, int]]]:
    out: dict[int, list[tuple[int, int, int]]] = {}
    for context, sequence, token, key, payload in iter_resource_children(path, None):
        if token == RUNTIME_TOKEN:
            out.setdefault(key, []).append((context, sequence, len(payload)))
    return out


def scan_raw_selected_refs(
    body: bytes,
    keys: set[int],
    *,
    kind_min: int,
    kind_max: int,
    show_invalid: bool,
) -> list[RawSelectedRefHit]:
    hits: list[RawSelectedRefHit] = []
    if not keys:
        return hits

    value = 0
    mask = (1 << 64) - 1
    for bit in range(len(body) * 8):
        value = ((value << 1) & mask) | read_msb_uint_at(body, bit, 1)
        if bit < 63 or value not in keys:
            continue

        key_bit = bit - 63
        if key_bit < 18:
            continue
        kind_present = read_msb_uint_at(body, key_bit - 18, 1)
        kind = read_msb_uint_at(body, key_bit - 17, 16)
        key_present = read_msb_uint_at(body, key_bit - 1, 1)
        valid = kind_present == 1 and key_present == 1 and kind_min <= kind <= kind_max
        if show_invalid or valid:
            meta_bit = key_bit + 64
            meta0, meta_bit = read_optional_msb_at(body, meta_bit, 32, BIAS32)
            meta1, meta_bit = read_optional_msb_at(body, meta_bit, 32, BIAS32)
            meta2, meta_bit = read_optional_msb_at(body, meta_bit, 32, BIAS32)
            hits.append(
                RawSelectedRefHit(
                    bit=key_bit,
                    kind=kind,
                    key=value,
                    meta=(meta0, meta1, meta2),
                    end_bit=meta_bit,
                    kind_present=kind_present,
                    key_present=key_present,
                )
            )
    return hits


def keep_entry(entry: SelectedRefEntry, args: argparse.Namespace) -> bool:
    if args.slot is not None and entry.slot not in args.slot:
        return False
    if args.key is not None and entry.key not in args.key:
        return False
    if args.kind is not None and entry.kind not in args.kind:
        return False
    return True


def format_entry(entry: SelectedRefEntry) -> str:
    kind = "-" if entry.kind is None else f"0x{entry.kind:04x}/{entry.kind - BIAS16}"
    key = "-" if entry.key is None else f"0x{entry.key:016x}"
    meta = ",".join("-" if value is None else str(value) for value in entry.meta)
    return (
        f"slot={entry.slot:3d} bit=0x{entry.start_bit:x}..0x{entry.end_bit:x} "
        f"kind={kind} key={key} meta={meta}"
    )


def format_raw_hit(hit: RawSelectedRefHit, runtime_contexts: list[tuple[int, int, int]]) -> str:
    refs = ",".join(
        f"ctx={context}/seq=0x{sequence:x}/len={length}"
        for context, sequence, length in runtime_contexts[:3]
    )
    if len(runtime_contexts) > 3:
        refs += f",+{len(runtime_contexts) - 3}"
    meta = ",".join("-" if value is None else str(value) for value in hit.meta)
    return (
        f"bit=0x{hit.bit:x}..0x{hit.end_bit:x} kind=0x{hit.kind:04x}/{hit.kind - BIAS16} "
        f"key=0x{hit.key:016x} kind_present={hit.kind_present} "
        f"key_present={hit.key_present} meta={meta} runtime_refs={refs or '-'}"
    )


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "jsonl",
        nargs="+",
        type=Path,
        help="decrypted BAP JSONL files or directories containing decrypted_bap.jsonl files",
    )
    parser.add_argument("--context", action="append", type=parse_int)
    parser.add_argument("--slot", action="append", type=parse_int)
    parser.add_argument("--kind", action="append", type=parse_int)
    parser.add_argument("--key", action="append", type=parse_int)
    parser.add_argument(
        "--raw-scan-runtime-keys",
        action="store_true",
        help=(
            "bit-scan selected-character bodies for known 0x0eb6ac38 runtime "
            "keys; useful for full selected snapshots that are not sparse deltas"
        ),
    )
    parser.add_argument("--raw-kind-min", type=parse_int, default=0x8000)
    parser.add_argument("--raw-kind-max", type=parse_int, default=0x9FFF)
    parser.add_argument(
        "--raw-show-invalid",
        action="store_true",
        help="show raw key hits even when presence bits or compact-kind range do not look like selected refs",
    )
    parser.add_argument(
        "--only-hits",
        action="store_true",
        help="suppress selected-reference bodies with no matching structured/raw hits",
    )
    args = parser.parse_args()

    contexts = set(args.context) if args.context else None
    paths = expand_jsonl_inputs(args.jsonl)
    if not paths:
        raise SystemExit("no decrypted_bap.jsonl files found")

    show_path = len(paths) > 1
    for path in paths:
        prefix = f"{path}: " if show_path else ""
        runtime_key_contexts: dict[int, list[tuple[int, int, int]]] = {}
        if args.raw_scan_runtime_keys:
            if args.key is not None:
                runtime_key_contexts = {key: [] for key in args.key}
            else:
                runtime_key_contexts = collect_runtime_key_contexts(path)

        for context, sequence, body in iter_selected_bodies(path, contexts):
            if args.raw_scan_runtime_keys:
                hits = scan_raw_selected_refs(
                    body,
                    set(runtime_key_contexts),
                    kind_min=args.raw_kind_min,
                    kind_max=args.raw_kind_max,
                    show_invalid=args.raw_show_invalid,
                )
                if args.kind is not None:
                    hits = [hit for hit in hits if hit.kind in args.kind]
                if args.key is not None:
                    hits = [hit for hit in hits if hit.key in args.key]
                if args.only_hits and not hits:
                    continue
                print(f"{prefix}ctx={context} seq=0x{sequence:x} len={len(body)} raw_hits={len(hits)}")
                for hit in hits:
                    print(f"  {format_raw_hit(hit, runtime_key_contexts.get(hit.key, []))}")
                continue

            try:
                count, entries, end_bit = parse_selected_refs(body)
            except (EOFError, ValueError) as exc:
                print(f"{prefix}ctx={context} seq=0x{sequence:x} len={len(body)} error={exc}")
                continue
            shown = [entry for entry in entries if keep_entry(entry, args)]
            if args.slot is None and args.kind is None and args.key is None:
                shown = entries
            if args.only_hits and not shown:
                continue
            print(
                f"{prefix}ctx={context} seq=0x{sequence:x} len={len(body)} "
                f"count={count if count is not None else '-'} entries={len(entries)} "
                f"end_bit=0x{end_bit:x} remaining_bits=0x{len(body) * 8 - end_bit:x}"
            )
            for entry in shown:
                print(f"  {format_entry(entry)}")


if __name__ == "__main__":
    main()
