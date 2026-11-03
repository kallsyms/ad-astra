#!/usr/bin/env python3
"""Preserve original owned display-resource bodies for the scoped Emblem trial."""

import argparse
import hashlib
import json
import runpy
import sys
from pathlib import Path


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--trace", type=Path, required=True)
    parser.add_argument("--native-reader", type=Path, required=True)
    parser.add_argument("--schema", type=Path, required=True)
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    sys.path.insert(0, str(args.tools))
    from analyze_bap7b_capture import parse_bap7b_payload

    native = runpy.run_path(str(args.native_reader))
    definitions = json.loads(args.schema.read_text())
    data = args.trace.read_bytes()
    rows, requests = [], []
    schemas = {0x30D274D2: 0x808017FD, 0xEB4B8439: 0x80801714, 0xE274E8AF: 0x80801810}
    for line in data.splitlines():
        try:
            frame = json.loads(line)
        except json.JSONDecodeError:
            continue  # A live prefix can end inside the last JSONL append.
        if frame.get("kind") != "bap_frame":
            continue
        payload = bytes.fromhex(frame.get("payload_hex", ""))
        if frame.get("direction") == "client_to_server" and frame.get("id") == 10:
            if payload[:2] in (b"\x01\xf8", b"\x01\xf9", b"\x01\x93", b"\x03\x21", b"\x03\x22"):
                requests.append({k: frame.get(k) for k in ("frame_order", "frame_ts", "conn_index", "context", "payload_hex")})
        if frame.get("direction") != "server_to_client":
            continue
        resource = None
        if frame.get("id") == 123:
            resource = payload
        elif frame.get("id") == 11 and payload.startswith(bytes.fromhex("00c800ce")):
            # Existing root-reviewed C00ce bootstrap framing: 32-bit status/
            # method, five-bit type3,16-bit length, then unaligned resource bytes.
            reader = native["Reader"](payload)
            reader.uint(32)
            if reader.uint(5) != 3:
                continue
            length = reader.uint(16)
            resource = bytes(reader.uint(8) for _ in range(length))
        if resource is None:
            continue
        for parent in parse_bap7b_payload(frame, resource):
            for child in parent.children:
                if child.key != 0x200000000EF35EC8 or child.token not in (*schemas, 0x7D473C17):
                    continue
                row = {k: frame.get(k) for k in ("frame_order", "frame_ts", "conn_index", "context")}
                row.update(parent_type=parent.parent_type, parent_key=f"{parent.parent_key:016x}",
                           sequence=parent.sequence, flags=parent.flags, token=f"{child.token:08x}",
                           key=f"{child.key:016x}", body_hex=child.payload.hex(),
                           body_sha256=hashlib.sha256(child.payload).hexdigest())
                if child.payload and child.token in schemas:
                    reader = native["Reader"](child.payload)
                    decoded = native["decode"](reader, definitions, schemas[child.token])
                    row.update(schema=f"{schemas[child.token]:08x}", bits_consumed=reader.position)
                    if child.token == 0x30D274D2:
                        row["world_display"] = decoded.get(4)
                        equipment = decoded.get(3, {}).get(6, [])
                        if len(equipment) > 12:
                            row["world_slot12"] = equipment[12]
                    elif child.token == 0xEB4B8439:
                        row["selected_level_display"] = decoded.get(17)
                        keys = decoded.get(5, [])
                        if len(keys) > 12:
                            row["selected_slot12"] = keys[12]
                    else:
                        row["compact_level_display"] = decoded.get(3)
                rows.append(row)
    receipt = {"trace_sha256": hashlib.sha256(data).hexdigest(), "trace_bytes": len(data),
               "native_reader_sha256": hashlib.sha256(args.native_reader.read_bytes()).hexdigest(),
               "schema_sha256": hashlib.sha256(args.schema.read_bytes()).hexdigest(),
               "requests": requests, "records": rows,
               "limits": "Original-body extraction and native decode only. No cache-application or UI inference. Zero-length invalidations remain explicit. P3 bodies are retained unchanged without assigning a new display reader."}
    with args.output.open("x") as stream:
        json.dump(receipt, stream, indent=2)
        stream.write("\n")
    print(json.dumps({"output": str(args.output), "records": len(rows), "requests": len(requests)}))


if __name__ == "__main__":
    main()
