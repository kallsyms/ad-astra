#!/usr/bin/env python3
"""Read-only native character-resource prefix receipt; bulk packets stay remote."""
import argparse
import hashlib
import json
import struct
import sys
from pathlib import Path


def read_prefix(body, reader_type, roster, world=False):
    reader = reader_type(body)
    key = reader.read_uint(64) if reader.read_bit() else None
    identity = None
    if reader.read_bit():
        identity = [reader.read_uint(8) - 128 if reader.read_bit() else None for _ in range(3)]
    appearance = None
    if reader.read_bit():
        appearance = (reader.read_uint(234) << 6).to_bytes(30, "big").hex()
    result = {"embedded_key": f"{key:016x}" if key is not None else None,
              "race_gender_class": identity, "appearance_hex": appearance,
              "body_sha256": hashlib.sha256(body).hexdigest()}
    if roster:
        history_present = reader.read_bit()
        if history_present:
            result["build_limit"] = "History present; prefix-only receipt avoids guessing its variable layout"
        elif reader.read_bit():
            values = []
            for index in range(4):
                if not reader.read_bit():
                    values.append(None)
                    continue
                raw = reader.read_uint(32)
                values.append(raw - 0x80000000 if index == 0 else struct.unpack(">f", raw.to_bytes(4, "big"))[0])
            result["build_first_four"] = values
    elif world and reader.read_bit():
        values = []
        for index in range(4):
            if not reader.read_bit():
                values.append(None)
                continue
            raw = reader.read_uint(32)
            values.append(raw - 0x80000000 if index == 0 else struct.unpack(">f", raw.to_bytes(4, "big"))[0])
        result["build_first_four"] = values
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--trace", type=Path, required=True)
    parser.add_argument("--key", default="200000000ef35ec8")
    parser.add_argument("--after-frame", type=int, default=0)
    parser.add_argument("--include-body", action="store_true",
                        help="Include small original owned character-card bodies for independent review")
    args = parser.parse_args()
    sys.path.insert(0, str(args.source / "tools"))
    from analyze_bap7b_capture import parse_bap7b_payload
    from summarize_selected_refs import BitReader
    output = []
    for line in args.trace.read_text().splitlines():
        try:
            frame = json.loads(line)
        except json.JSONDecodeError:
            continue
        if frame.get("kind") != "bap_frame" or frame.get("frame_order", 0) <= args.after_frame:
            continue
        payload = bytes.fromhex(frame.get("payload_hex", ""))
        resource = None
        if frame.get("id") == 123 and frame.get("direction") == "server_to_client":
            resource = payload
        elif frame.get("id") == 11 and payload[:4] == bytes.fromhex("00c800ce"):
            reader = BitReader(payload)
            reader.read_uint(32)
            if reader.read_uint(5) != 3:
                continue
            length = reader.read_uint(16)
            resource = bytes(reader.read_uint(8) for _ in range(length))
        if resource is None:
            continue
        for parent in parse_bap7b_payload(frame, resource):
            for child in parent.children:
                if child.token not in (0x7D473C17, 0xEB4B8439, 0x30D274D2):
                    continue
                if child.key != int(args.key, 16) or not child.payload:
                    continue
                output.append({"frame": frame["frame_order"], "parent_type": parent.parent_type,
                               "token": f"{child.token:08x}", "key": args.key,
                               **({"body_hex": child.payload.hex()} if args.include_body else {}),
                               **read_prefix(child.payload, BitReader, child.token == 0x7D473C17,
                                             child.token == 0x30D274D2)})
    print(json.dumps(output, indent=2))


if __name__ == "__main__":
    main()
