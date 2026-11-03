#!/usr/bin/env python3
"""Decode only the retained initial World records from the two closed239 runs."""
import hashlib
import json
from pathlib import Path
import sys

REPO = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(REPO / "tools"))
from decode_bap_schema_bits import BitReader
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


class Reader(BitReader):
    def u(self, width):
        return self.read_uint(width)


base = Path(__file__).resolve().parent
source = base / "selected-initial-world001.json"
records = json.loads(source.read_text())
elf = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
assert hashlib.sha256(elf.read_bytes()).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
output = []
for phase in records:
    assert len(phase["records"]) == 1
    row = phase["records"][0]
    body = bytes.fromhex(row["payload_hex"])
    assert len(body) == row["bytes"] == 1616
    assert hashlib.sha256(body).hexdigest() == row["sha256"]
    reader = Reader(body)
    tree = native.read(reader, 0x808017fd)
    consumed = reader.nbit
    padding = reader.remaining()
    assert consumed == 12927 and padding == 1 and reader.u(padding) == 0
    assert tree[0]["present"] and tree[0]["value"] == int(row["key"], 16)
    build = tree[3]["value"]
    patterns = [entry[0]["value"][0]["value"] - 128 for entry in build[4]["value"]]
    perks = [entry[0]["value"] - 32768 for entry in build[9]["value"]]
    assert patterns == ([32, -1, 7, 9, 13] if phase["phase"] == "A" else [23, -1, 7, 9, 13])
    assert (208 in perks) == (phase["phase"] == "A")
    output.append(dict(phase=phase["phase"], frame=row["frame"], bytes=len(body),
                       sha256=row["sha256"], schema="808017fd", consumed_bits=consumed,
                       padding_bits=padding, full_identity_present=True,
                       patterns=patterns, perks=perks))
path = base / "initial-native-proof001.json"
encoded = (json.dumps(output, indent=2) + "\n").encode()
assert not path.exists() or path.read_bytes() == encoded
path.write_bytes(encoded)
print(json.dumps(dict(cards=len(output), sha256=hashlib.sha256(encoded).hexdigest())))
