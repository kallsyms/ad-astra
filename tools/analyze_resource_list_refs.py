#!/usr/bin/env python3
"""Compare BAP 0x7b resource-list fixtures and scan child key references."""

from __future__ import annotations

import argparse
import binascii
import hashlib
import json
from dataclasses import dataclass
from pathlib import Path


CHILD_HEADER_LEN = 16
PARENT_HEADER_LEN = 21
RUNTIME_ITEM_TOKEN = 0x0EB6AC38
ACCOUNT_TOKEN = 0xB5DF2907
SELECTED_TOKEN = 0xEB4B8439
ITEM_KIND_BEFORE_KEY_BITS = 17


@dataclass(frozen=True)
class Child:
    token: int
    key: int
    body: bytes


@dataclass(frozen=True)
class Parent:
    typ: int
    key: int
    sequence: int
    flags: int
    children: tuple[Child, ...]


@dataclass(frozen=True)
class ResourceFrame:
    path: Path
    frame_order: int
    context: int
    payload: bytes
    parents: tuple[Parent, ...]


def u32(data: bytes, offset: int) -> int:
    return int.from_bytes(data[offset : offset + 4], "big")


def u64(data: bytes, offset: int) -> int:
    return int.from_bytes(data[offset : offset + 8], "big")


def parse_resource_list(payload: bytes) -> tuple[Parent, ...]:
    if len(payload) < 4:
        raise ValueError("payload too short for parent count")
    parent_count = u32(payload, 0)
    offset = 4
    parents: list[Parent] = []
    for _ in range(parent_count):
        if offset + PARENT_HEADER_LEN > len(payload):
            raise ValueError(f"parent header truncated at 0x{offset:x}")
        typ = u32(payload, offset)
        parent_key = u64(payload, offset + 4)
        sequence = u32(payload, offset + 12)
        flags = payload[offset + 16]
        child_count = u32(payload, offset + 17)
        offset += PARENT_HEADER_LEN
        children: list[Child] = []
        for _ in range(child_count):
            if offset + CHILD_HEADER_LEN > len(payload):
                raise ValueError(f"child header truncated at 0x{offset:x}")
            token = u32(payload, offset)
            child_key = u64(payload, offset + 4)
            body_len = u32(payload, offset + 12)
            body_start = offset + CHILD_HEADER_LEN
            body_end = body_start + body_len
            if body_end > len(payload):
                raise ValueError(f"child body truncated at 0x{body_start:x}")
            children.append(Child(token=token, key=child_key, body=payload[body_start:body_end]))
            offset = body_end
        parents.append(Parent(typ=typ, key=parent_key, sequence=sequence, flags=flags, children=tuple(children)))
    if offset != len(payload):
        raise ValueError(f"trailing bytes after resource list: {len(payload) - offset}")
    return tuple(parents)


def load_resource_frame(path: Path, frame_order: int) -> ResourceFrame:
    with path.open("r", encoding="utf-8") as handle:
        for line in handle:
            row = json.loads(line)
            if row.get("kind") != "bap_frame":
                continue
            if row.get("direction") != "server_to_client":
                continue
            if int(row.get("id", -1)) != 0x7B:
                continue
            if int(row.get("frame_order", -1)) != frame_order:
                continue
            payload = bytes.fromhex(row["payload_hex"])
            return ResourceFrame(
                path=path,
                frame_order=frame_order,
                context=int(row.get("context", 0)),
                payload=payload,
                parents=parse_resource_list(payload),
            )
    raise SystemExit(f"did not find server 0x7b frame_order={frame_order} in {path}")


def child_map(frame: ResourceFrame) -> dict[tuple[int, int], Child]:
    out: dict[tuple[int, int], Child] = {}
    for parent in frame.parents:
        for child in parent.children:
            out[(child.token, child.key)] = child
    return out


def read_msb_bits(data: bytes, bit_offset: int, width: int) -> int:
    out = 0
    for i in range(width):
        absolute = bit_offset + i
        byte_index = absolute // 8
        bit_index = 7 - (absolute % 8)
        out <<= 1
        if 0 <= byte_index < len(data) and data[byte_index] & (1 << bit_index):
            out |= 1
    return out


def scan_key_bits(body: bytes, key: int) -> list[tuple[int, int | None]]:
    bit_len = len(body) * 8
    hits: list[tuple[int, int | None]] = []
    for bit in range(0, max(0, bit_len - 64 + 1)):
        if read_msb_bits(body, bit, 64) != key:
            continue
        kind_bit = bit - ITEM_KIND_BEFORE_KEY_BITS
        kind = None
        if 0 <= kind_bit <= bit_len - 16:
            kind = read_msb_bits(body, kind_bit, 16)
        hits.append((bit, kind))
    return hits


def raw_item_kind(child: Child) -> int | None:
    if child.token != RUNTIME_ITEM_TOKEN or len(child.body) * 8 < 217 + 16:
        return None
    return read_msb_bits(child.body, 217, 16)


def sha8(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()[:8]


def h64(value: int) -> str:
    return f"0x{value:016x}"


def h32(value: int) -> str:
    return f"0x{value:08x}"


def summarize_frame(label: str, frame: ResourceFrame) -> None:
    children = child_map(frame)
    print(f"{label}: {frame.path}:{frame.frame_order} ctx={frame.context} parents={len(frame.parents)} children={len(children)} payload_len={len(frame.payload)}")
    for parent_index, parent in enumerate(frame.parents):
        print(
            f"  parent[{parent_index}] type={parent.typ} key={h64(parent.key)} "
            f"seq=0x{parent.sequence:x} flags=0x{parent.flags:x} children={len(parent.children)}"
        )


def compare_children(left: ResourceFrame, right: ResourceFrame, left_label: str, right_label: str) -> None:
    left_children = child_map(left)
    right_children = child_map(right)
    left_keys = set(left_children)
    right_keys = set(right_children)

    only_left = sorted(left_keys - right_keys)
    only_right = sorted(right_keys - left_keys)
    changed = sorted(
        key
        for key in left_keys & right_keys
        if left_children[key].body != right_children[key].body
    )

    print()
    print(f"only in {left_label}: {len(only_left)}")
    for token, key in only_left:
        child = left_children[(token, key)]
        kind = raw_item_kind(child)
        suffix = f" raw_kind=0x{kind:04x}" if kind is not None else ""
        print(f"  {h32(token)} {h64(key)} len={len(child.body)} sha={sha8(child.body)}{suffix}")

    print()
    print(f"only in {right_label}: {len(only_right)}")
    for token, key in only_right:
        child = right_children[(token, key)]
        kind = raw_item_kind(child)
        suffix = f" raw_kind=0x{kind:04x}" if kind is not None else ""
        print(f"  {h32(token)} {h64(key)} len={len(child.body)} sha={sha8(child.body)}{suffix}")

    print()
    print(f"changed shared children: {len(changed)}")
    for token, key in changed:
        lchild = left_children[(token, key)]
        rchild = right_children[(token, key)]
        lkind = raw_item_kind(lchild)
        rkind = raw_item_kind(rchild)
        kind = ""
        if lkind is not None or rkind is not None:
            kind = f" raw_kind=0x{lkind or 0:04x}->0x{rkind or 0:04x}"
        print(
            f"  {h32(token)} {h64(key)} len={len(lchild.body)}->{len(rchild.body)} "
            f"sha={sha8(lchild.body)}->{sha8(rchild.body)}{kind}"
        )


def scan_references(frame: ResourceFrame, keys: list[int]) -> None:
    children = child_map(frame)
    print()
    print(f"bit-level key references in frame {frame.frame_order}:")
    for key in keys:
        print(f"  key {h64(key)}")
        found = False
        for (token, child_key), child in sorted(children.items()):
            hits = scan_key_bits(child.body, key)
            if not hits:
                continue
            found = True
            hit_text = ", ".join(
                f"bit=0x{bit:x}/kind={('n/a' if kind is None else f'0x{kind:04x}')}" for bit, kind in hits[:12]
            )
            if len(hits) > 12:
                hit_text += f", ... +{len(hits) - 12}"
            print(f"    in {h32(token)} {h64(child_key)} len={len(child.body)}: {hit_text}")
        if not found:
            print("    no hits")


def parse_key_list(values: list[str]) -> list[int]:
    out: list[int] = []
    for value in values:
        for part in value.replace(",", "+").replace("|", "+").split("+"):
            part = part.strip()
            if part:
                out.append(int(part, 0))
    return out


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--left", type=Path, required=True)
    parser.add_argument("--left-frame", type=int, required=True)
    parser.add_argument("--left-label", default="left")
    parser.add_argument("--right", type=Path, required=True)
    parser.add_argument("--right-frame", type=int, required=True)
    parser.add_argument("--right-label", default="right")
    parser.add_argument("--scan-key", action="append", default=[])
    parser.add_argument("--scan-right-only-runtime-items", action="store_true")
    args = parser.parse_args()

    left = load_resource_frame(args.left, args.left_frame)
    right = load_resource_frame(args.right, args.right_frame)

    summarize_frame(args.left_label, left)
    summarize_frame(args.right_label, right)
    compare_children(left, right, args.left_label, args.right_label)

    scan_keys = parse_key_list(args.scan_key)
    if args.scan_right_only_runtime_items:
        left_children = child_map(left)
        right_children = child_map(right)
        for token, key in sorted(set(right_children) - set(left_children)):
            if token == RUNTIME_ITEM_TOKEN:
                scan_keys.append(key)
    if scan_keys:
        scan_references(right, scan_keys)


if __name__ == "__main__":
    try:
        main()
    except BrokenPipeError:
        pass
