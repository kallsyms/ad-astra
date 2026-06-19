#!/usr/bin/env python3
"""Summarize BAP 0x0eb6ac38 runtime rows from decrypted 0x7b captures."""

from __future__ import annotations

import argparse
from collections import defaultdict
from dataclasses import dataclass
import hashlib
import json
from pathlib import Path
from typing import Iterable

from analyze_bap7b_capture import parse_bap7b_payload


RUNTIME_TOKEN = 0x0EB6AC38
RUNTIME_ROW_LEN = 155
RUNTIME_KEY_BIT = 0x1
COMPACT_KIND_BIT = 0xD9
COMPACT_KIND_WIDTH = 16
TAIL_SELECTOR_OFFSET = 0x6B


@dataclass(frozen=True)
class RuntimeRow:
    path: Path
    context: int
    sequence: int
    frame_order: int | None
    child_index: int
    key: int
    body: bytes

    @property
    def compact_kind(self) -> int | None:
        if len(self.body) * 8 < COMPACT_KIND_BIT + COMPACT_KIND_WIDTH:
            return None
        return read_msb_uint_at(self.body, COMPACT_KIND_BIT, COMPACT_KIND_WIDTH)

    @property
    def embedded_key(self) -> int | None:
        if len(self.body) * 8 < RUNTIME_KEY_BIT + 64:
            return None
        return read_msb_uint_at(self.body, RUNTIME_KEY_BIT, 64)

    @property
    def tail_selector(self) -> int | None:
        if len(self.body) < TAIL_SELECTOR_OFFSET + 2:
            return None
        return int.from_bytes(
            self.body[TAIL_SELECTOR_OFFSET : TAIL_SELECTOR_OFFSET + 2],
            "big",
        )


def parse_int(text: str) -> int:
    return int(text, 0)


def read_msb_uint_at(data: bytes, bit: int, width: int) -> int:
    value = 0
    for offset in range(width):
        pos = bit + offset
        value = (value << 1) | ((data[pos // 8] >> (7 - pos % 8)) & 1)
    return value


def fmt_opt_hex(value: int | None, width: int) -> str:
    if value is None:
        return "-"
    return f"0x{value:0{width}x}"


def iter_jsonl_paths(paths: Iterable[Path], traffic_roots: Iterable[Path]) -> list[Path]:
    seen: set[Path] = set()
    out: list[Path] = []
    for path in paths:
        if path in seen:
            continue
        seen.add(path)
        out.append(path)
    for root in traffic_roots:
        for path in sorted(root.rglob("decrypted_bap.jsonl")):
            if path in seen:
                continue
            seen.add(path)
            out.append(path)
    return out


def iter_runtime_rows(paths: Iterable[Path], contexts: set[int] | None) -> Iterable[RuntimeRow]:
    for path in paths:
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
                        if child.token != RUNTIME_TOKEN:
                            continue
                        yield RuntimeRow(
                            path=path,
                            context=context,
                            sequence=parent.sequence,
                            frame_order=int(doc["frame_order"]) if doc.get("frame_order") is not None else None,
                            child_index=child.child_index,
                            key=child.key,
                            body=child.payload,
                        )


def keep_row(row: RuntimeRow, args: argparse.Namespace) -> bool:
    if args.key is not None and row.key not in args.key:
        return False
    if args.kind is not None and row.compact_kind not in args.kind:
        return False
    if args.length is not None and len(row.body) not in args.length:
        return False
    if args.only_embedded_key_mismatch and row.embedded_key == row.key:
        return False
    return True


def print_row(row: RuntimeRow, *, show_hex: bool) -> None:
    sha = hashlib.sha1(row.body).hexdigest()[:8]
    embedded = row.embedded_key
    key_match = "-" if embedded is None else str(embedded == row.key).lower()
    print(
        f"{row.path}: ctx={row.context} seq=0x{row.sequence:x} "
        f"frame_order={row.frame_order if row.frame_order is not None else '-'} "
        f"child={row.child_index} key=0x{row.key:016x} len={len(row.body)} "
        f"kind={fmt_opt_hex(row.compact_kind, 4)} "
        f"tail16={fmt_opt_hex(row.tail_selector, 4)} "
        f"embedded_key_match={key_match} sha={sha}"
    )
    if show_hex:
        print(f"  body={row.body.hex()}")


def print_groups(rows: list[RuntimeRow]) -> None:
    grouped: dict[tuple[int | None, int | None, int], list[RuntimeRow]] = defaultdict(list)
    for row in rows:
        grouped[(row.compact_kind, row.tail_selector, len(row.body))].append(row)
    for (kind, tail, length), group in sorted(
        grouped.items(),
        key=lambda item: (
            -len(item[1]),
            -1 if item[0][0] is None else item[0][0],
            -1 if item[0][1] is None else item[0][1],
            item[0][2],
        ),
    ):
        sample_keys = " ".join(f"0x{row.key:016x}" for row in group[:6])
        if len(group) > 6:
            sample_keys += f" +{len(group) - 6}"
        print(
            f"kind={fmt_opt_hex(kind, 4)} tail16={fmt_opt_hex(tail, 4)} "
            f"len={length} rows={len(group)} keys={sample_keys}"
        )


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("jsonl", nargs="*", type=Path, help="decrypted_bap.jsonl capture(s)")
    parser.add_argument(
        "--traffic-root",
        action="append",
        type=Path,
        default=[],
        help="recursively scan decrypted_bap.jsonl files under this capture root",
    )
    parser.add_argument("--context", action="append", type=parse_int)
    parser.add_argument("--key", action="append", type=parse_int)
    parser.add_argument("--kind", action="append", type=parse_int)
    parser.add_argument("--length", action="append", type=parse_int)
    parser.add_argument(
        "--only-embedded-key-mismatch",
        action="store_true",
        help="show only rows whose bit-packed root.0 key differs from the child key",
    )
    parser.add_argument("--show-hex", action="store_true")
    parser.add_argument("--group-by-kind-tail", action="store_true")
    args = parser.parse_args()
    jsonl_paths = iter_jsonl_paths(args.jsonl, args.traffic_root)
    if not jsonl_paths:
        parser.error("provide at least one jsonl path or --traffic-root")

    contexts = set(args.context) if args.context else None
    rows = [row for row in iter_runtime_rows(jsonl_paths, contexts) if keep_row(row, args)]
    if args.group_by_kind_tail:
        print_groups(rows)
        return 0

    for row in rows:
        print_row(row, show_hex=args.show_hex)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
