#!/usr/bin/env python3
"""Reassemble one register-relative object per RPCS3 D1 trace-ring hit."""

from __future__ import annotations

import argparse
import hashlib
import json
from pathlib import Path
import re


CAPTURE_RE = re.compile(
    r"^(?P<reg>r\d+)\+(?P<offset>[0-9a-fA-F]{8})@(?P<addr>[0-9a-fA-F]{8}):(?P<data>[0-9a-fA-F]*)$"
)


def parse_int(value: str) -> int:
    return int(value, 0)


def trace_response(path: Path, pc: int) -> str:
    prefix = f"Qd1TraceDump:{pc:08x}"
    matches = [line for line in path.read_text(errors="replace").splitlines() if line.startswith(prefix)]
    if not matches:
        raise ValueError(f"no {prefix} response in {path}")
    line = matches[-1]
    marker = " -> "
    if marker not in line:
        raise ValueError(f"malformed trace response in {path}")
    return line.split(marker, 1)[1]


def parse_hits(response: str, pc: int) -> list[tuple[dict[str, int], list[str]]]:
    hits: list[tuple[dict[str, int], list[str]]] = []
    for part in response.split("|"):
        if not part.startswith("hit,"):
            continue
        fields = part.split(",")
        if len(fields) < 5 or int(fields[1], 16) != pc:
            continue
        values = {
            "pc": int(fields[1], 16),
            "thread": int(fields[2], 16),
            "lr": int(fields[3], 16),
            "ctr": int(fields[4], 16),
        }
        captures: list[str] = []
        for field in fields[5:]:
            name, separator, raw = field.partition("=")
            if not separator:
                continue
            if name == "cap":
                captures.append(raw)
                continue
            if name.endswith("m"):
                continue
            try:
                values[name] = int(raw, 16)
            except ValueError:
                pass
        hits.append((values, captures))
    return hits


def assemble(captures: list[str], register: str, size: int) -> tuple[bytes, int, int]:
    output = bytearray(size)
    covered = bytearray(size)
    base: int | None = None
    chunk_count = 0
    for raw in captures:
        match = CAPTURE_RE.fullmatch(raw)
        if not match or match.group("reg").lower() != register:
            continue
        offset = int(match.group("offset"), 16)
        address = int(match.group("addr"), 16)
        data = bytes.fromhex(match.group("data"))
        if offset + len(data) > size:
            raise ValueError(
                f"capture {register}+0x{offset:x} length 0x{len(data):x} exceeds object size 0x{size:x}"
            )
        candidate_base = (address - offset) & 0xFFFFFFFF
        if base is None:
            base = candidate_base
        elif base != candidate_base:
            raise ValueError(f"capture base changed: 0x{base:08x} != 0x{candidate_base:08x}")
        for index, value in enumerate(data, start=offset):
            if covered[index] and output[index] != value:
                raise ValueError(f"conflicting capture byte at object offset 0x{index:x}")
            output[index] = value
            covered[index] = 1
        chunk_count += 1
    if not chunk_count:
        raise ValueError(f"no captures for {register}")
    try:
        first_gap = covered.index(0)
    except ValueError:
        first_gap = -1
    if first_gap >= 0:
        raise ValueError(f"object is incomplete; first uncovered byte is 0x{first_gap:x}")
    assert base is not None
    return bytes(output), base, chunk_count


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("log", type=Path)
    parser.add_argument("--pc", type=parse_int, required=True)
    parser.add_argument("--reg", default="r29")
    parser.add_argument("--size", type=parse_int, required=True)
    parser.add_argument("--output-dir", type=Path, required=True)
    args = parser.parse_args()

    register = args.reg.lower()
    if not re.fullmatch(r"r\d+", register):
        parser.error("--reg must look like r29")
    if args.size <= 0:
        parser.error("--size must be positive")

    response = trace_response(args.log, args.pc)
    hits = parse_hits(response, args.pc)
    if not hits:
        raise SystemExit(f"no hits for PC 0x{args.pc:08x}")

    args.output_dir.mkdir(parents=True, exist_ok=True)
    summary = []
    for index, (values, captures) in enumerate(hits, start=1):
        data, base, chunk_count = assemble(captures, register, args.size)
        output = args.output_dir / f"hit-{index:02d}.bin"
        output.write_bytes(data)
        summary.append(
            {
                "index": index,
                "path": output.name,
                "pc_hex": f"{values['pc']:08x}",
                "thread_hex": f"{values['thread']:016x}",
                "lr_hex": f"{values['lr']:016x}",
                "ctr_hex": f"{values['ctr']:016x}",
                "base_hex": f"{base:08x}",
                "register": register,
                "size": len(data),
                "chunk_count": chunk_count,
                "sha256": hashlib.sha256(data).hexdigest(),
                "header_hex": data[:8].hex(),
            }
        )

    summary_path = args.output_dir / "summary.json"
    summary_path.write_text(json.dumps(summary, indent=2) + "\n")
    print(summary_path)
    print(json.dumps(summary, indent=2))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
