#!/usr/bin/env python3
"""Inspect native peer parameters-update/request without changing server state.

Recovered from v1.24 009100e0/00910458 and 00910754/00910848. Unsupported
members fail explicitly: native object sizes do not delimit encoded members.
This bounded inspector supports the desired-activity launch carrier and several
simple neighboring members, not arbitrary complete world-controller snapshots.
"""

from __future__ import annotations

import argparse
from collections import Counter
from dataclasses import asdict, dataclass
import json
from pathlib import Path

from decode_bap_schema_bits import BitReader


PARAMETERS_UPDATE = 0x25
PARAMETERS_REQUEST = 0x26
NATIVE_SIZES = {PARAMETERS_UPDATE: 0xAC20, PARAMETERS_REQUEST: 0xAC18}
MEMBER_COUNT = 23


@dataclass(frozen=True)
class ActivityDescriptor:
    resolver_control: int
    resolved_activity_index: int
    checkpoint_ordinal: int
    identifier_hex: str
    identifier_hash: int


@dataclass(frozen=True)
class DesiredActivity:
    descriptor: ActivityDescriptor
    optional_activity_ids: list[int | None]


def activity_descriptor(reader: BitReader) -> ActivityDescriptor:
    # Schema8080198e, shared with the BAP global-activity descriptor.
    control = reader.read_uint(3) - 1
    index = reader.read_uint(16) - 0x8000
    checkpoint = reader.read_uint(8) - 0x80
    identifier = bytes(reader.read_uint(8) ^ 0x80 for _ in range(40))
    return ActivityDescriptor(control, index, checkpoint, identifier.hex(), reader.read_uint(32))


def optional_activity_id(reader: BitReader) -> int | None:
    # 009127b0/00912904: one means the -1 sentinel; zero precedes 11 bits.
    return None if reader.read_bit() else reader.read_uint(11)


def member_value(reader: BitReader, member: int) -> dict:
    if member == 5:
        descriptor = activity_descriptor(reader)
        count = reader.read_uint(3)
        if count > 6:
            raise ValueError("desired-activity ID count exceeds native capacity6")
        return asdict(DesiredActivity(descriptor, [optional_activity_id(reader) for _ in range(count)]))
    if member == 6:
        return {"activity_id": optional_activity_id(reader)}
    if member == 8:
        return {
            "descriptor": asdict(activity_descriptor(reader)),
            "activity_nonce": reader.read_uint(64),
            "instance_id": reader.read_uint(64),
            "random_seed": reader.read_uint(32),
        }
    # Widths from registered native codecs, documented in ghidra-world-structs.
    # Preserve raw codes where bias or intent has not been independently named.
    widths = {
        0: [6, 9, 8], 1: [5, 5, 5, 1, 1, 5, 2],
        3: [64, 64, 32, 32, 16], 9: [2, 1], 10: [5, 2, 5, 1],
        11: [4], 12: [6, 6, 2, 6, 64, 1], 15: [64, 5],
        16: [1], 17: [4, 4, 20], 18: [1], 19: [6],
        20: [3, 5, 5, 8], 21: [7, 3, 20],
    }
    if member == 7:
        return {"activity_id": optional_activity_id(reader), "unknown_04": reader.read_uint(8),
                "unknown_08": reader.read_uint(20)}
    if member not in widths:
        raise ValueError(f"unsupported goal member{member} at bit{reader.nbit}; cannot skip a native size")
    return {"wire_codes": [reader.read_uint(width) for width in widths[member]]}


def decode_parameters(reader: BitReader, kind: int) -> dict:
    if kind not in NATIVE_SIZES:
        raise ValueError(f"unsupported peer kind{kind}")
    start = reader.nbit
    out = {"kind": kind, "members": {}}
    if kind == PARAMETERS_REQUEST:
        out["unknown_00"] = reader.read_uint(64)
        out["full_snapshot"] = bool(reader.read_bit())
        mask = reader.read_uint(64)
        if mask >> MEMBER_COUNT:
            raise ValueError("request contains out-of-range goal member bits")
        out["requested_mask"] = mask
        for member in range(MEMBER_COUNT):
            if mask & (1 << member):
                out["members"][member] = member_value(reader, member)
    else:
        out["full_snapshot"] = bool(reader.read_bit())
        out["unknown_00"] = reader.read_uint(64)
        # 00921948 encodes ceil(23/16)=2 group bits for each member mask.
        clear_groups = reader.read_uint(2)
        value_groups = reader.read_uint(2)
        clear_mask = 0
        for member in range(MEMBER_COUNT):
            if clear_groups & (1 << (member // 16)) and reader.read_bit():
                clear_mask |= 1 << member
        out["clear_mask"] = clear_mask
        # Value-presence bits are interleaved with member bodies, unlike clears.
        for member in range(MEMBER_COUNT):
            if value_groups & (1 << (member // 16)) and reader.read_bit():
                out["members"][member] = member_value(reader, member)
    out["body_bits"] = reader.nbit - start
    return out


def decode_control_packet(payload: bytes) -> list[dict]:
    reader = BitReader(payload)
    if not reader.read_bit():
        raise ValueError("connected-channel payload requires reliable-message extraction first")
    messages = []
    while reader.read_bit():
        kind = reader.read_uint(6)
        size = reader.read_uint(16)
        if size != NATIVE_SIZES.get(kind):
            raise ValueError(f"unsupported peer kind/native size {kind}/{size}")
        messages.append(decode_parameters(reader, kind))
    if reader.remaining() >= 8 or reader.read_uint(reader.remaining()):
        raise ValueError("nonzero padding or trailing bytes after control packet")
    return messages


def decode_reliable_message(payload: bytes, bits: int) -> dict:
    """Decode one completely reassembled message, with its exact bit extent."""
    if bits < 22 or len(payload) != (bits + 7) // 8:
        raise ValueError("invalid reliable message extent")
    reader = BitReader(payload)
    kind = reader.read_uint(6)
    size = reader.read_uint(16)
    if size != NATIVE_SIZES.get(kind):
        raise ValueError(f"unsupported peer kind/native size {kind}/{size}")
    message = decode_parameters(reader, kind)
    if reader.nbit != bits or reader.read_uint(reader.remaining()):
        raise ValueError("reliable message extent or padding differs from decoded body")
    return message


def survey_jsonl(path: Path) -> dict:
    kinds: Counter[int] = Counter()
    matches = []
    total = 0
    plaintext_packets = 0
    with path.open() as stream:
        for line in stream:
            row = json.loads(line)
            total += 1
            if "plaintext_hex" not in row:
                continue
            plaintext_packets += 1
            payload = bytes.fromhex(row["plaintext_hex"])
            if not payload or payload[0] & 0xC0 != 0xC0:
                continue
            kind = payload[0] & 63
            kinds[kind] += 1
            if kind not in NATIVE_SIZES:
                continue
            result = {key: row[key] for key in ("frame", "time", "src", "dst") if key in row}
            try:
                result["messages"] = decode_control_packet(payload)
            except (ValueError, EOFError) as exc:
                result["error"] = str(exc)
            matches.append(result)
    if not plaintext_packets:
        raise ValueError("no plaintext_hex records; BAP traces and packet-length logs do not contain peer plaintext")
    return {"packets": plaintext_packets, "input_rows": total,
            "rows_without_plaintext": total - plaintext_packets,
            "first_control_kinds": dict(kinds), "matches": matches,
            "scope": "First linked control message only; reliable-channel records and later linked kinds are not surveyed."}


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    source = parser.add_mutually_exclusive_group(required=True)
    source.add_argument("--hex", help="Decrypted standalone peer-control packet")
    source.add_argument("--reliable-hex", help="Completely reassembled reliable peer message")
    source.add_argument("--jsonl", type=Path, help="d1-p2p-decode JSONL with plaintext_hex")
    parser.add_argument("--bits", type=int, help="Exact reassembled reliable message bit count")
    args = parser.parse_args()
    if bool(args.reliable_hex) != (args.bits is not None):
        parser.error("--reliable-hex and --bits must be used together")
    try:
        if args.reliable_hex:
            result = decode_reliable_message(bytes.fromhex(args.reliable_hex), args.bits)
        elif args.jsonl:
            result = survey_jsonl(args.jsonl)
        else:
            result = decode_control_packet(bytes.fromhex(args.hex))
    except (ValueError, EOFError) as exc:
        parser.error(str(exc))
    print(json.dumps(result, indent=2))


if __name__ == "__main__":
    main()
