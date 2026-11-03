#!/usr/bin/env python3
"""Decode the closed008 original S01 envelopes without assuming application."""

import copy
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


def variable_map(fields):
    tail = field(fields, "60")["value"]
    wrapper = field(tail, "4")["value"]
    return field(wrapper, "0"), field(wrapper, "4")


root = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/personal-respawn-key-008")
audit = root / "server/s01-envelope-audit.json"
elf = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf")
assert hashlib.sha256(elf.read_bytes()).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
source = json.loads(audit.read_text())
native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
decoded = []
for row in source["rows"]:
    body = bytes.fromhex(row["body_hex"])
    reader = Reader(body)
    fields = native.read(reader, 0x80800B8F)
    consumed = reader.nbit
    padding = len(body) * 8 - consumed
    assert 0 <= padding < 8 and all(reader.u(1) == 0 for _ in range(padding))
    count, entries = variable_map(fields)
    variables = []
    for entry in entries["value"]:
        value = field(entry, "18")["value"]
        variables.append({"key": f"{field(value, '0')['value']:08x}", "value": field(value, "4")["value"]})
    assert len(variables) == count["value"]
    decoded.append(dict(row, consumed_bits=consumed, zero_padding_bits=padding,
                        native_fields=fields, variables=variables))

setup = next(row for row in decoded if row["frame"] == 1898)
original = next(row for row in reversed(decoded) if row["connection"] == 1 and row["frame"] < 1898)
assert setup["context"] == 229 and setup["token_sha256"] == original["token_sha256"]
assert len(setup["variables"]) == 7 and len(original["variables"]) == 6
normal = setup["variables"][-1]
assert normal["key"] == "1f8692de" and normal["value"]["handle"] == "8080000f"
assert field(normal["value"]["fields"], "0")["value"] == 0x40400000
normalized = copy.deepcopy(setup["native_fields"])
count, entries = variable_map(normalized)
count["value"] = 6
entries["value"] = entries["value"][:6]
assert normalized == original["native_fields"]
assert not any(row["frame"] > 1898 for row in decoded)
result = {"status": "emitted native S01 setup valid; live application gate failed; no measured leg",
          "trace": source["trace"], "trace_sha256": source["trace_sha256"],
          "input_audit_sha256": hashlib.sha256(audit.read_bytes()).hexdigest(),
          "original_frame": original["frame"], "setup_frame": 1898, "setup_context": 229,
          "setup_token_matches_primary": True, "later_S01": False,
          "sole_setup_difference": "variable count6→7 and appended1f8692de/8080000f/Real3; every original field/entry held",
          "rows": decoded,
          "limit": "Body/header/whole-write proof does not establish the current simulation copied or consumed this unsolicited row."}
with (root / "server/native-s01-audit.json").open("x") as output:
    json.dump(result, output, indent=2)
    output.write("\n")
print(json.dumps({key: value for key, value in result.items() if key != "rows"}))
