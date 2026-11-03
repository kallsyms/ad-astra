#!/usr/bin/env python3
"""Decode original cold-trial S01 bodies with exact native ELF metadata."""
import argparse
import hashlib
import json
from pathlib import Path
import sys
sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/source/tools")
from analyze_selected_account import parse_response_payload
from decode_bap_schema_bits import BitReader
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient

class Reader(BitReader):
    u = BitReader.read_uint

p = argparse.ArgumentParser()
p.add_argument("--trace", type=Path, required=True)
p.add_argument("--target", type=int, required=True)
p.add_argument("--output", type=Path, required=True)
a = p.parse_args()
elf = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf")
assert hashlib.sha256(elf.read_bytes()).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
results = []
for line in a.trace.open():
    row = json.loads(line)
    if row.get("kind") != "bap_frame" or row.get("direction") != "server_to_client" or row.get("id") != 0x09:
        continue
    payload = bytes.fromhex(row["payload_hex"])
    parsed = parse_response_payload(payload)
    if not parsed or parsed[0] != 1:
        continue
    kind, declared, body, tail = parsed
    assert declared == len(body) == 236 and not tail
    reader = Reader(body)
    decoded = native.read(reader, 0x80800B8F)
    assert reader.nbit == len(body) * 8 == 1888
    nested = next(x["value"] for x in decoded if x["offset"] == "60")
    timestamp = next(x["value"] for x in nested if x["offset"] == "4c0")
    assert timestamp == a.target
    normalized = bytearray(body)
    for bit in range(1055, 1119):
        normalized[bit // 8] &= ~(1 << (7 - bit % 8))
    normalized_sha = hashlib.sha256(normalized).hexdigest()
    assert normalized_sha == "8286ef00905a143d8624f9209908a9ef109b0092fcf8ad388368ead937c21c76"
    results.append({"connection":row["conn_index"],"frame":row["frame_order"],"frame_ts":row["frame_ts"],
                    "body_bits":len(body)*8,"consumed_bits":reader.nbit,"body_hex":body.hex(),
                    "body_sha256":hashlib.sha256(body).hexdigest(),"normalized_sha256":normalized_sha,
                    "WorldServerTime":timestamp,"decoded_native_fields":decoded})
assert results
with a.output.open("x") as f:
    json.dump({"trace":str(a.trace),"trace_sha256":hashlib.sha256(a.trace.read_bytes()).hexdigest(),
               "elf":str(elf),"rows":results},f,indent=2)
    f.write("\n")
print(json.dumps([{"frame":r["frame"],"timestamp":r["WorldServerTime"],"body_sha256":r["body_sha256"]} for r in results]))

