#!/usr/bin/env python3
"""Independently decode the five actual queued-writer S01 test bodies."""

import argparse
import copy
import hashlib
import json
from pathlib import Path
import re
import struct
import sys

sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/source/tools")
from audit_guardian_dispatch import differences
from decode_bap_schema_bits import BitReader
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


class Reader(BitReader):
    u = BitReader.read_uint


def field(fields, offset):
    matches = [entry for entry in fields if entry["offset"] == offset]
    assert len(matches) == 1
    return matches[0]


def variable_map(fields):
    tail = field(fields, "60")["value"]
    wrapper = field(tail, "4")["value"]
    return field(wrapper, "0"), field(wrapper, "4")


def entry_value(entry):
    row = field(entry, "18")["value"]
    return field(row, "0")["value"], field(row, "4")["value"]


parser = argparse.ArgumentParser()
parser.add_argument("--log", type=Path, required=True)
parser.add_argument("--output", type=Path, required=True)
args = parser.parse_args()
elf = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf")
elf_sha = hashlib.sha256(elf.read_bytes()).hexdigest()
assert elf_sha == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
rows = []
for line in args.log.read_text().splitlines():
    text = json.loads(line).get("Output", "")
    match = re.search(r"actual queued-writer (\S+) S01 hex=([0-9a-f]+)", text)
    if match is None:
        continue
    label, payload = match.groups()
    body = bytes.fromhex(payload)
    reader = Reader(body)
    fields = native.read(reader, 0x80800B8F)
    consumed = reader.nbit
    padding = len(body) * 8 - consumed
    assert 0 <= padding < 8
    assert all(reader.u(1) == 0 for _ in range(padding))
    count, entries = variable_map(fields)
    assert count["value"] == len(entries["value"])
    variables = [entry_value(entry) for entry in entries["value"]]
    if label == "cleanup-original":
        assert len(variables) == 6
        assert all(key != 0x1F8692DE for key, _ in variables)
    else:
        assert len(variables) == 7
        key, value = variables[-1]
        assert key == 0x1F8692DE and value["selector_present"] and value["handle"] == "8080000f"
        scalar = field(value["fields"], "0")["value"]
        expected = 7.0 if label == "B7" else 3.0
        assert scalar == struct.unpack(">I", struct.pack(">f", expected))[0]
    rows.append({"label": label, "body_hex": payload, "body_sha256": hashlib.sha256(body).hexdigest(),
                 "consumed_bits": consumed, "zero_padding_bits": padding, "native_fields": fields})

assert [row["label"] for row in rows] == ["setup3", "A1-control3", "B7", "A2-3", "cleanup-original"]
assert rows[0]["body_hex"] == rows[1]["body_hex"] == rows[3]["body_hex"]
original = rows[4]["native_fields"]
normalized = copy.deepcopy(rows[0]["native_fields"])
count, entries = variable_map(normalized)
count["value"] = 6
entries["value"] = entries["value"][:6]
assert normalized == original
delta = differences(rows[1]["native_fields"], rows[2]["native_fields"])
assert len(delta) == 1 and delta[0]["reference"] == 0x40400000 and delta[0]["generated"] == 0x40E00000
a, b = [bytes.fromhex(row["body_hex"]) for row in rows[1:3]]
changed = [bit for bit in range(len(a) * 8)
           if (a[bit // 8] ^ b[bit // 8]) & (1 << (7 - bit % 8))]
assert len(changed) == 2
proof = {"status": "synthetic actual queued-writer prerequisite; no live scalar/UI result",
         "elf": str(elf), "elf_sha256": elf_sha,
         "log": str(args.log), "log_sha256": hashlib.sha256(args.log.read_bytes()).hexdigest(),
         "rows": rows, "sole_native_delta": delta, "changed_body_bits": changed,
         "limits": ["Setup appends one typed entry and changes count; measured legs change only its Real payload.",
                    "Whole-write tests separately prove original server caches stay held and writer drift is rejected.",
                    "Native effective map application and cleanup to default5 still require guarded live readback."]}
with args.output.open("x") as output:
    json.dump(proof, output, indent=2)
    output.write("\n")
print(json.dumps({"output": str(args.output), "sha256": hashlib.sha256(args.output.read_bytes()).hexdigest(),
                  "sole_native_delta": delta, "changed_body_bits": changed}))
