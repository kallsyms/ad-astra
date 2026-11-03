#!/usr/bin/env python3
"""Check only the existing closed Council003 S01 maps for the spawn guard key."""
import hashlib
import json
from pathlib import Path
import sys

sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/source/tools")
from decode_bap_schema_bits import BitReader
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


class Reader(BitReader):
    u = BitReader.read_uint


def field(fields, offset):
    return next(entry for entry in fields if entry["offset"] == offset)


trace = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/spawn-slice-fallback-qualification-003/server/traces-run-001/decrypted_bap.jsonl")
elf = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf")
assert hashlib.sha256(elf.read_bytes()).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
digest, unique, count = hashlib.sha256(), {}, 0
with trace.open("rb") as stream:
    for line in stream:
        digest.update(line)
        row = json.loads(line)
        if row.get("kind") != "bap_frame" or row.get("direction") != "server_to_client" or row.get("id") != 9:
            continue
        payload = bytes.fromhex(row.get("payload_hex", ""))
        if len(payload) < 17 or int.from_bytes(payload[9:13], "big") != 1:
            continue
        body = payload[17:]
        assert len(body) == int.from_bytes(payload[13:17], "big")
        count += 1
        key = hashlib.sha256(body).hexdigest()
        if key in unique:
            continue
        reader = Reader(body)
        fields = native.read(reader, 0x80800B8F)
        consumed, padding = reader.nbit, len(body) * 8 - reader.nbit
        assert 0 <= padding < 8 and all(reader.u(1) == 0 for _ in range(padding))
        tail = field(fields, "60")["value"]
        wrapper = field(tail, "4")["value"]
        entries = field(wrapper, "4")["value"]
        variables = []
        for entry in entries:
            value = field(entry, "18")["value"]
            variables.append(dict(key=f'{field(value, "0")["value"]:08x}', value=field(value, "4")["value"]))
        assert len(variables) == field(wrapper, "0")["value"]
        unique[key] = dict(frame=row["frame_order"], connection=row["conn_index"], context=row["context"],
            body_bytes=len(body), body_sha256=key, body_hex=body.hex(), consumed_bits=consumed,
            padding_bits=padding, variables=variables,
            matching_key=[value for value in variables if value["key"] == "6fe14f01"])
assert digest.hexdigest() == "ed524cb5dd53bbd88d0b6f4ffe420899abbd2b152116d6036f66da000e34f1a2"
result = dict(id="accepted-Council003-emitted-key-eligibility001", trace=str(trace),
    trace_sha256=digest.hexdigest(), S01_rows=count, unique_bodies=list(unique.values()),
    key_present_in_any_emitted_map=any(value["matching_key"] for value in unique.values()),
    limits="Complete emitted S01 check only; absence does not exclude separately installed/default effective-map assignments. No native read or runtime control.")
root = Path("/tmp/d1-phase-index-spawn001")
root.mkdir(exist_ok=True)
output = root / "council-key001.json"
with output.open("x") as stream:
    json.dump(result, stream, indent=2)
    stream.write("\n")
print(json.dumps(dict(output=str(output), sha256=hashlib.sha256(output.read_bytes()).hexdigest(),
    S01_rows=count, unique_bodies=len(unique), summaries=[dict(frame=value["frame"],
        connection=value["connection"], variables=len(value["variables"]),
        matching_key=value["matching_key"]) for value in unique.values()])))
