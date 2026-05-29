#!/usr/bin/env python3
"""Summarize and search decrypted BAP 0x7b resource-list pushes."""

from __future__ import annotations

import argparse
from collections import defaultdict
from dataclasses import dataclass
import hashlib
import json
from pathlib import Path
import re
import string
import sys


DEFAULT_MARKER_WORDS = (
    0x00320000,
    0x00340000,
    0x00350000,
    0x00360000,
    0x003B0000,
    0x003C0000,
    0x003D0000,
    0x60472771,
    0x02393B8A,
    0x811C9DC5,
    0xC08E4EE2,
    0xD42D3BFA,
    0xD42D3C00,
    0x3DD689F8,
    0x3DD689FC,
    0x0779AF64,
    0x80822007,
    0x80822009,
    0x8082200E,
    0x80822010,
)


@dataclass(frozen=True)
class ChildRecord:
    frame_order: int | None
    context: int | None
    frame_index: int | None
    parent_index: int
    child_index: int
    parent_type: int
    parent_key: int
    sequence: int
    flags: int
    token: int
    key: int
    payload: bytes


@dataclass(frozen=True)
class ParentRecord:
    frame_order: int | None
    context: int | None
    frame_index: int | None
    parent_index: int
    parent_type: int
    parent_key: int
    sequence: int
    flags: int
    child_count: int
    children: tuple[ChildRecord, ...]


def read_u32(data: bytes, offset: int) -> int:
    require(data, offset, 4)
    return int.from_bytes(data[offset : offset + 4], "big")


def read_u64(data: bytes, offset: int) -> int:
    require(data, offset, 8)
    return int.from_bytes(data[offset : offset + 8], "big")


def require(data: bytes, offset: int, size: int) -> None:
    if offset + size > len(data):
        raise ValueError(f"wanted {size} byte(s) at 0x{offset:x}, len=0x{len(data):x}")


def parse_bap7b_payload(doc: dict[str, object], payload: bytes) -> list[ParentRecord]:
    offset = 0
    parent_count = read_u32(payload, offset)
    if parent_count > 0x1000 and payload.startswith(b"\x00\xc8"):
        # Some decrypted server payload streams include the status prefix; the
        # current capture's 0x7b payloads do not, but accepting both avoids a
        # footgun when comparing alternate decryptors.
        offset = 2
        parent_count = read_u32(payload, offset)
    offset += 4
    if parent_count > 0x1000:
        raise ValueError(f"implausible parent count {parent_count}")

    parents: list[ParentRecord] = []
    frame_order = int_or_none(doc.get("frame_order"))
    context = int_or_none(doc.get("context"))
    frame_index = int_or_none(doc.get("frame_index"))
    for parent_index in range(parent_count):
        parent_type = read_u32(payload, offset)
        parent_key = read_u64(payload, offset + 4)
        sequence = read_u32(payload, offset + 12)
        flags = payload[offset + 16]
        child_count = read_u32(payload, offset + 17)
        offset += 21
        if child_count > 0x10000:
            raise ValueError(f"implausible child count {child_count} at parent {parent_index}")

        children: list[ChildRecord] = []
        for child_index in range(child_count):
            token = read_u32(payload, offset)
            key = read_u64(payload, offset + 4)
            payload_len = read_u32(payload, offset + 12)
            offset += 16
            require(payload, offset, payload_len)
            child_payload = payload[offset : offset + payload_len]
            offset += payload_len
            children.append(
                ChildRecord(
                    frame_order=frame_order,
                    context=context,
                    frame_index=frame_index,
                    parent_index=parent_index,
                    child_index=child_index,
                    parent_type=parent_type,
                    parent_key=parent_key,
                    sequence=sequence,
                    flags=flags,
                    token=token,
                    key=key,
                    payload=child_payload,
                )
            )

        parents.append(
            ParentRecord(
                frame_order=frame_order,
                context=context,
                frame_index=frame_index,
                parent_index=parent_index,
                parent_type=parent_type,
                parent_key=parent_key,
                sequence=sequence,
                flags=flags,
                child_count=child_count,
                children=tuple(children),
            )
        )

    if offset != len(payload):
        raise ValueError(f"trailing bytes after resource list: parsed 0x{offset:x}, len=0x{len(payload):x}")
    return parents


def int_or_none(value: object) -> int | None:
    if value is None:
        return None
    return int(value)


def load_records(path: Path) -> tuple[int, list[ParentRecord], list[ChildRecord]]:
    frame_count = 0
    parents: list[ParentRecord] = []
    children: list[ChildRecord] = []
    with path.open("r", encoding="utf-8") as infile:
        for line_no, line in enumerate(infile, 1):
            line = line.strip()
            if not line:
                continue
            doc = json.loads(line)
            if doc.get("kind") != "bap_frame":
                continue
            msg_id = int(doc.get("id", -1))
            if msg_id != 0x7B:
                continue
            payload_hex = doc.get("payload_hex")
            if not isinstance(payload_hex, str):
                continue
            frame_count += 1
            payload = bytes.fromhex(payload_hex)
            try:
                frame_parents = parse_bap7b_payload(doc, payload)
            except ValueError as exc:
                raise ValueError(f"{path}:{line_no}: {exc}") from exc
            parents.extend(frame_parents)
            for parent in frame_parents:
                children.extend(parent.children)
    return frame_count, parents, children


def sha8(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()[:8]


def fmt_opt(value: int | None) -> str:
    return "-" if value is None else str(value)


def fmt_words(data: bytes, limit: int) -> str:
    words: list[str] = []
    for offset in range(0, min(len(data), limit * 4), 4):
        chunk = data[offset : offset + 4]
        if len(chunk) < 4:
            words.append(chunk.hex())
        else:
            words.append(f"{int.from_bytes(chunk, 'big'):08x}")
    return " ".join(words)


def printable_runs(data: bytes, min_len: int = 4) -> list[str]:
    allowed = set(string.printable.encode("ascii")) - {0x0B, 0x0C}
    runs: list[str] = []
    current = bytearray()
    for value in data:
        if value in allowed and value not in (0x0A, 0x0D, 0x09):
            current.append(value)
            continue
        add_run(runs, current, min_len)
        current.clear()
    add_run(runs, current, min_len)
    return runs


def low7_runs(data: bytes, min_len: int = 5) -> list[str]:
    stripped = bytes(value & 0x7F for value in data)
    return printable_runs(stripped, min_len=min_len)


def add_run(runs: list[str], current: bytearray, min_len: int) -> None:
    if len(current) < min_len:
        return
    text = current.decode("ascii", errors="replace")
    text = re.sub(r"[\x00-\x1f]+", ".", text)
    if len(text.strip(".")) >= min_len:
        runs.append(text[:96])


def find_word_hits(data: bytes, words: set[int]) -> list[tuple[int, int, bool]]:
    hits: list[tuple[int, int, bool]] = []
    if not words:
        return hits
    for offset in range(0, max(0, len(data) - 3)):
        word = int.from_bytes(data[offset : offset + 4], "big")
        if word in words:
            hits.append((offset, word, offset % 4 == 0))
    return hits


def parse_u32(text: str) -> int:
    return int(text, 0) & 0xFFFFFFFF


def parse_hex_bytes(text: str) -> bytes:
    compact = re.sub(r"[^0-9a-fA-F]", "", text)
    if len(compact) % 2:
        raise argparse.ArgumentTypeError(f"odd number of hex digits in {text!r}")
    return bytes.fromhex(compact)


def search_bytes(data: bytes, needles: list[bytes]) -> list[tuple[int, bytes]]:
    hits: list[tuple[int, bytes]] = []
    for needle in needles:
        start = 0
        while True:
            offset = data.find(needle, start)
            if offset < 0:
                break
            hits.append((offset, needle))
            start = offset + 1
    return hits


def dump_payloads(children: list[ChildRecord], out_dir: Path) -> None:
    out_dir.mkdir(parents=True, exist_ok=True)
    for child in children:
        order = child.frame_order if child.frame_order is not None else -1
        context = child.context if child.context is not None else -1
        name = (
            f"order-{order:04d}_ctx-{context:02d}_p{child.parent_type}"
            f"_seq-{child.sequence:08x}_c{child.child_index}"
            f"_tok-{child.token:08x}_key-{child.key:016x}"
            f"_len-{len(child.payload):05d}_sha-{sha8(child.payload)}.bin"
        )
        (out_dir / name).write_bytes(child.payload)


def summarize_parents(frame_count: int, parents: list[ParentRecord]) -> None:
    print(f"frames={frame_count} parents={len(parents)}")
    by_parent: dict[tuple[int, int], list[ParentRecord]] = defaultdict(list)
    for parent in parents:
        by_parent[(parent.parent_type, parent.parent_key)].append(parent)
    for (parent_type, parent_key), group in sorted(by_parent.items()):
        contexts = ",".join(fmt_opt(item.context) for item in group)
        sequences = ",".join(f"{item.sequence:x}" for item in group)
        flags = ",".join(f"{item.flags:x}" for item in group)
        print(
            f"parent type={parent_type} key=0x{parent_key:016x} "
            f"uses={len(group)} contexts={contexts} sequences={sequences} flags={flags}"
        )


def print_timeline(parents: list[ParentRecord]) -> None:
    print("\ntimeline:")
    for parent in sorted(parents, key=lambda item: ((item.frame_order or -1), item.parent_index)):
        child_parts = [
            f"{child.child_index}:tok=0x{child.token:08x},key=0x{child.key:016x},len={len(child.payload)},sha={sha8(child.payload)}"
            for child in parent.children
        ]
        print(
            f"  order={fmt_opt(parent.frame_order)} ctx={fmt_opt(parent.context)} "
            f"parent={parent.parent_type}/0x{parent.parent_key:016x} "
            f"seq=0x{parent.sequence:x} flags=0x{parent.flags:x} "
            f"children={len(parent.children)}"
        )
        if child_parts:
            print("    " + " | ".join(child_parts))


def summarize_children(
    children: list[ChildRecord],
    marker_words: set[int],
    byte_needles: list[bytes],
    *,
    word_limit: int,
    string_limit: int,
) -> None:
    by_child: dict[tuple[int, int], list[ChildRecord]] = defaultdict(list)
    for child in children:
        by_child[(child.token, child.key)].append(child)

    print(f"children={len(children)} groups={len(by_child)}")
    for (token, key), group in sorted(by_child.items()):
        total_len = sum(len(item.payload) for item in group)
        print(f"\nchild token=0x{token:08x} key=0x{key:016x} uses={len(group)} total_len={total_len}")
        for child in group:
            print(
                f"  order={fmt_opt(child.frame_order)} ctx={fmt_opt(child.context)} "
                f"frame={fmt_opt(child.frame_index)} parent={child.parent_type}"
                f"/0x{child.parent_key:016x} seq=0x{child.sequence:x} flags=0x{child.flags:x} "
                f"child_index={child.child_index} len={len(child.payload)} sha={sha8(child.payload)}"
            )
            if word_limit > 0:
                print(f"    words={fmt_words(child.payload, word_limit)}")
            if string_limit > 0:
                strings = printable_runs(child.payload)[:string_limit]
                if strings:
                    print("    ascii=" + " | ".join(repr(item) for item in strings))
                stripped = low7_runs(child.payload)[:string_limit]
                if stripped and stripped != strings:
                    print("    low7=" + " | ".join(repr(item) for item in stripped))
            word_hits = find_word_hits(child.payload, marker_words)
            if word_hits:
                print("    word_hits=" + format_word_hits(word_hits))
            byte_hits = search_bytes(child.payload, byte_needles)
            if byte_hits:
                print("    byte_hits=" + format_byte_hits(byte_hits))


def format_word_hits(hits: list[tuple[int, int, bool]]) -> str:
    parts = []
    for offset, word, aligned in hits[:40]:
        suffix = "" if aligned else "/unaligned"
        parts.append(f"0x{word:08x}@0x{offset:x}{suffix}")
    if len(hits) > 40:
        parts.append(f"...+{len(hits) - 40}")
    return " ".join(parts)


def format_byte_hits(hits: list[tuple[int, bytes]]) -> str:
    parts = []
    for offset, needle in hits[:40]:
        parts.append(f"{needle.hex()}@0x{offset:x}")
    if len(hits) > 40:
        parts.append(f"...+{len(hits) - 40}")
    return " ".join(parts)


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("jsonl", type=Path, help="decrypted_bap.jsonl file")
    parser.add_argument("--dump-payloads", type=Path, help="write child payload blobs to this directory")
    parser.add_argument(
        "--marker-word",
        action="append",
        default=[],
        help="additional u32 marker word to search for; accepts decimal or 0x hex",
    )
    parser.add_argument(
        "--no-default-markers",
        action="store_true",
        help="only search words supplied by --marker-word",
    )
    parser.add_argument(
        "--find-bytes",
        action="append",
        default=[],
        type=parse_hex_bytes,
        help="hex byte sequence to search in child payloads",
    )
    parser.add_argument("--word-limit", type=int, default=12, help="u32 words to print per child payload")
    parser.add_argument("--string-limit", type=int, default=4, help="string runs to print per child payload")
    parser.add_argument("--timeline", action="store_true", help="print push order with compact child lists")
    return parser.parse_args()


def main() -> int:
    args = parse_args()
    marker_words = set() if args.no_default_markers else set(DEFAULT_MARKER_WORDS)
    marker_words.update(parse_u32(item) for item in args.marker_word)

    frame_count, parents, children = load_records(args.jsonl)
    summarize_parents(frame_count, parents)
    if args.timeline:
        print_timeline(parents)
    summarize_children(
        children,
        marker_words,
        args.find_bytes,
        word_limit=max(args.word_limit, 0),
        string_limit=max(args.string_limit, 0),
    )
    if args.dump_payloads:
        dump_payloads(children, args.dump_payloads)
        print(f"\nwrote {len(children)} payload(s) to {args.dump_payloads}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
