#!/usr/bin/env python3
"""Decode the activity launch descriptor inside ordinary BAP 0006 requests.

Native 0048e7f0 special-cases internal request_activity_host kind8 through
0048e5bc. It is not emitted as selected-account C08 kind8. This intentionally
inspects only its recovered prefix, not the unknown remaining host schema.
"""
from __future__ import annotations

import argparse
from dataclasses import asdict
import json
from pathlib import Path

from decode_bap_schema_bits import BitReader
from decode_world_goal_parameters import activity_descriptor


def decode_service_select(payload: bytes) -> dict:
    if len(payload) != 0x100F:
        raise ValueError("service select must have its native 4111-byte extent")
    variant = payload[0]
    name = b""
    if variant == 1:
        length = int.from_bytes(payload[1:3], "big")
        if length > 512:
            raise ValueError("service name exceeds native capacity")
        name = payload[3:3 + length]
        offset = 0x203
    elif variant == 3:
        offset = 1
    else:
        raise ValueError(f"unsupported service select variant {variant}")
    block = payload[offset:offset + 0xE0C]
    selector_length = int.from_bytes(block[:2], "big")
    host_length = int.from_bytes(block[0x202:0x204], "big")
    if selector_length > 512 or host_length > 0xC00:
        raise ValueError("service selector or host schema exceeds native capacity")
    reader = BitReader(block[0x204:0x204 + host_length])
    header = {"unknown_00": reader.read_uint(4) - 1,
              "unknown_04": reader.read_uint(32),
              "unknown_08": reader.read_uint(2) - 1}
    descriptor = asdict(activity_descriptor(reader))
    return {"variant": variant, "service_name_hex": name.hex(),
            "selector_hex": block[2:2 + selector_length].hex(),
            "host_request_bytes": host_length, "host_header": header,
            "descriptor": descriptor, "unknown_host_bits": reader.remaining(),
            "unknown_e04": int.from_bytes(block[0xE04:0xE0C], "big")}


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("trace", type=Path, help="decrypted BAP JSONL")
    args = parser.parse_args()
    found = []
    for line in args.trace.read_text().splitlines():
        row = json.loads(line)
        if row.get("direction") != "client_to_server" or row.get("id") != 6:
            continue
        item = {key: row[key] for key in ("frame_order", "frame_ts", "conn_index", "context") if key in row}
        try:
            item.update(decode_service_select(bytes.fromhex(row["payload_hex"])))
        except (ValueError, EOFError) as exc:
            item["error"] = str(exc)
        found.append(item)
    print(json.dumps({"service_select_requests": found}, indent=2))


if __name__ == "__main__":
    main()
