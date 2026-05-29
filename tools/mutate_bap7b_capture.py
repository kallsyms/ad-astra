#!/usr/bin/env python3
"""Apply fixed-length mutations to BAP 0x7b child payloads in a JSONL capture.

This is intentionally conservative: it only edits the selected child payload
bytes, rebuilds the surrounding 0x7b resource-list envelope, and refuses edits
that would change lengths.
"""

from __future__ import annotations

import argparse
from dataclasses import dataclass
import hashlib
import json
from pathlib import Path
import re
import sys


@dataclass
class Child:
    token: int
    key: int
    payload: bytearray


@dataclass
class Parent:
    parent_type: int
    parent_key: int
    sequence: int
    flags: int
    children: list[Child]


@dataclass(frozen=True)
class Mutation:
    kind: str
    offset: int
    data: bytes


def require(data: bytes | bytearray, offset: int, size: int) -> None:
    if offset < 0 or offset + size > len(data):
        raise ValueError(f"wanted {size} byte(s) at 0x{offset:x}, len=0x{len(data):x}")


def read_u32(data: bytes | bytearray, offset: int) -> int:
    require(data, offset, 4)
    return int.from_bytes(data[offset : offset + 4], "big")


def read_u64(data: bytes | bytearray, offset: int) -> int:
    require(data, offset, 8)
    return int.from_bytes(data[offset : offset + 8], "big")


def write_u32(out: bytearray, value: int) -> None:
    out.extend((value & 0xFFFFFFFF).to_bytes(4, "big"))


def write_u64(out: bytearray, value: int) -> None:
    out.extend((value & 0xFFFFFFFFFFFFFFFF).to_bytes(8, "big"))


def parse_7b(payload: bytes) -> list[Parent]:
    offset = 0
    parent_count = read_u32(payload, offset)
    offset += 4
    if parent_count > 0x1000:
        raise ValueError(f"implausible parent count {parent_count}")

    parents: list[Parent] = []
    for parent_index in range(parent_count):
        parent_type = read_u32(payload, offset)
        parent_key = read_u64(payload, offset + 4)
        sequence = read_u32(payload, offset + 12)
        flags = payload[offset + 16]
        child_count = read_u32(payload, offset + 17)
        offset += 21
        if child_count > 0x10000:
            raise ValueError(f"implausible child count {child_count} at parent {parent_index}")

        children: list[Child] = []
        for _ in range(child_count):
            token = read_u32(payload, offset)
            key = read_u64(payload, offset + 4)
            payload_len = read_u32(payload, offset + 12)
            offset += 16
            require(payload, offset, payload_len)
            children.append(Child(token=token, key=key, payload=bytearray(payload[offset : offset + payload_len])))
            offset += payload_len
        parents.append(
            Parent(
                parent_type=parent_type,
                parent_key=parent_key,
                sequence=sequence,
                flags=flags,
                children=children,
            )
        )

    if offset != len(payload):
        raise ValueError(f"trailing bytes after 0x7b payload: parsed 0x{offset:x}, len=0x{len(payload):x}")
    return parents


def build_7b(parents: list[Parent]) -> bytes:
    out = bytearray()
    write_u32(out, len(parents))
    for parent in parents:
        write_u32(out, parent.parent_type)
        write_u64(out, parent.parent_key)
        write_u32(out, parent.sequence)
        out.append(parent.flags & 0xFF)
        write_u32(out, len(parent.children))
        for child in parent.children:
            write_u32(out, child.token)
            write_u64(out, child.key)
            write_u32(out, len(child.payload))
            out.extend(child.payload)
    return bytes(out)


def sha8(data: bytes | bytearray) -> str:
    return hashlib.sha256(bytes(data)).hexdigest()[:8]


def parse_int(text: str) -> int:
    return int(text, 0)


def parse_hex_bytes(text: str) -> bytes:
    compact = re.sub(r"[^0-9a-fA-F]", "", text)
    if len(compact) % 2:
        raise argparse.ArgumentTypeError(f"odd number of hex digits in {text!r}")
    return bytes.fromhex(compact)


def parse_offset_hex(text: str, kind: str) -> Mutation:
    offset_text, sep, data_text = text.partition(":")
    if not sep:
        raise argparse.ArgumentTypeError(f"expected OFFSET:HEX for --{kind}")
    return Mutation(kind=kind, offset=parse_int(offset_text), data=parse_hex_bytes(data_text))


def parse_offset_len(text: str) -> Mutation:
    offset_text, sep, len_text = text.partition(":")
    if not sep:
        raise argparse.ArgumentTypeError("expected OFFSET:LEN for --zero")
    length = parse_int(len_text)
    if length <= 0:
        raise argparse.ArgumentTypeError("zero length must be positive")
    return Mutation(kind="zero", offset=parse_int(offset_text), data=b"\x00" * length)


def child_matches(args: argparse.Namespace, frame: dict[str, object], parent_index: int, child_index: int, child: Child) -> bool:
    if args.frame_order is not None and int(frame.get("frame_order", -1)) != args.frame_order:
        return False
    if args.context is not None and int(frame.get("context", -1)) != args.context:
        return False
    if parent_index != args.parent_index or child_index != args.child_index:
        return False
    if args.child_token is not None and child.token != args.child_token:
        return False
    if args.child_key is not None and child.key != args.child_key:
        return False
    return True


def apply_mutations(child: Child, mutations: list[Mutation]) -> list[str]:
    notes: list[str] = []
    for mutation in mutations:
        require(child.payload, mutation.offset, len(mutation.data))
        before = bytes(child.payload[mutation.offset : mutation.offset + len(mutation.data)])
        if mutation.kind == "write":
            child.payload[mutation.offset : mutation.offset + len(mutation.data)] = mutation.data
        elif mutation.kind == "xor":
            for index, value in enumerate(mutation.data):
                child.payload[mutation.offset + index] ^= value
        elif mutation.kind == "zero":
            child.payload[mutation.offset : mutation.offset + len(mutation.data)] = mutation.data
        else:
            raise ValueError(f"unknown mutation kind {mutation.kind!r}")
        after = bytes(child.payload[mutation.offset : mutation.offset + len(mutation.data)])
        notes.append(f"{mutation.kind}@0x{mutation.offset:x}:{before.hex()}->{after.hex()}")
    return notes


def mutate_capture(args: argparse.Namespace) -> int:
    mutations = list(args.write) + list(args.xor) + list(args.zero)
    if not mutations and not args.list:
        raise ValueError("no mutations supplied; use --list to inspect without editing")

    changed = 0
    listed = 0
    args.output.parent.mkdir(parents=True, exist_ok=True)
    with args.input.open("r", encoding="utf-8") as infile, args.output.open("w", encoding="utf-8") as outfile:
        for line_no, line in enumerate(infile, 1):
            stripped = line.strip()
            if not stripped:
                outfile.write(line)
                continue
            doc = json.loads(stripped)
            if doc.get("kind") != "bap_frame" or int(doc.get("id", -1)) != 0x7B:
                outfile.write(line)
                continue

            payload_hex = doc.get("payload_hex")
            if not isinstance(payload_hex, str):
                outfile.write(line)
                continue
            payload = bytes.fromhex(payload_hex)
            parents = parse_7b(payload)

            for parent_index, parent in enumerate(parents):
                for child_index, child in enumerate(parent.children):
                    if args.list:
                        listed += 1
                        print(
                            f"line={line_no} order={doc.get('frame_order')} ctx={doc.get('context')} "
                            f"parent={parent_index}:{parent.parent_type}/0x{parent.parent_key:016x} "
                            f"seq=0x{parent.sequence:x} child={child_index} "
                            f"token=0x{child.token:08x} key=0x{child.key:016x} "
                            f"len={len(child.payload)} sha={sha8(child.payload)}"
                        )
                    if changed == 0 and mutations and child_matches(args, doc, parent_index, child_index, child):
                        before_len = len(child.payload)
                        before_sha = sha8(child.payload)
                        notes = apply_mutations(child, mutations)
                        if len(child.payload) != before_len:
                            raise ValueError("internal error: child payload length changed")
                        after_sha = sha8(child.payload)
                        changed += 1
                        doc["payload_hex"] = build_7b(parents).hex()
                        doc["payload_len"] = len(bytes.fromhex(doc["payload_hex"]))
                        doc["mutation_note"] = {
                            "tool": "tools/mutate_bap7b_capture.py",
                            "line": line_no,
                            "frame_order": doc.get("frame_order"),
                            "context": doc.get("context"),
                            "parent_index": parent_index,
                            "child_index": child_index,
                            "token": f"0x{child.token:08x}",
                            "key": f"0x{child.key:016x}",
                            "before_sha256_8": before_sha,
                            "after_sha256_8": after_sha,
                            "mutations": notes,
                        }
            if changed and "mutation_note" in doc:
                outfile.write(json.dumps(doc, separators=(",", ":"), sort_keys=True) + "\n")
            else:
                outfile.write(line)

    if args.list:
        print(f"listed {listed} 0x7b child payload(s)")
    if mutations:
        if changed != 1:
            raise ValueError(f"matched {changed} child payload(s), wanted exactly 1")
        print(f"wrote mutated capture: {args.output}")
    return 0


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("input", type=Path, help="input decrypted_bap.jsonl")
    parser.add_argument("output", type=Path, help="output JSONL")
    parser.add_argument("--list", action="store_true", help="list 0x7b children while writing the output")
    parser.add_argument("--frame-order", type=parse_int, default=295, help="target frame_order, default first big retail 0x7b")
    parser.add_argument("--context", type=parse_int, help="optional target context")
    parser.add_argument("--parent-index", type=parse_int, default=0)
    parser.add_argument("--child-index", type=parse_int, default=0)
    parser.add_argument("--child-token", type=parse_int, help="optional target child token")
    parser.add_argument("--child-key", type=parse_int, help="optional target child key")
    parser.add_argument("--write", action="append", type=lambda text: parse_offset_hex(text, "write"), default=[])
    parser.add_argument("--xor", action="append", type=lambda text: parse_offset_hex(text, "xor"), default=[])
    parser.add_argument("--zero", action="append", type=parse_offset_len, default=[])
    return parser


def main(argv: list[str]) -> int:
    try:
        return mutate_capture(build_parser().parse_args(argv))
    except Exception as exc:
        print(f"error: {exc}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main(sys.argv[1:]))
