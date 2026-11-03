#!/usr/bin/env python3
"""Pristine native decode of the exact private actual-writer fixture outputs."""
import hashlib
import json
from pathlib import Path
import re
import sys

root = Path(sys.argv[1])
sys.path.insert(0, sys.argv[2])
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits

elf = Path(sys.argv[3])
elf_sha = hashlib.sha256(elf.read_bytes()).hexdigest()
assert elf_sha == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
reader = NativeSchemaReader(ElfImageClient(elf, 0x10000))
records = []
log = root / "focused008.stdout.jsonl"
for line in log.read_text().splitlines():
    m = re.search(r"object-timer-record action=(\w+) bits=(\d+) hex=([a-f0-9]+)",
                  json.loads(line).get("Output", ""))
    if not m:
        continue
    action, width, payload = m.groups()
    bits = Bits(bytes.fromhex(payload))
    reset, auth = bits.u(1), bits.u(1)
    assert reset == 0 and auth == 1
    fields = reader.read(bits, 0x808007D9)
    assert bits.u(1) == 0 and bits.pos == int(width)
    padding = len(bytes.fromhex(payload)) * 8 - bits.pos
    assert 0 <= padding < 8 and bits.u(padding) == 0
    records.append(dict(action=action, bits=int(width), payload=payload,
                        padding=padding, fields=fields))
    if action == "cleanup":
        break
assert [r["action"] for r in records] == ["setup_u", "prepare_a", "b", "a2", "cleanup"]


def dynamic(value):
    if isinstance(value, dict):
        if value.get("handle") == "808027e9":
            yield value
        for child in value.values():
            yield from dynamic(child)
    elif isinstance(value, list):
        for child in value:
            yield from dynamic(child)


for index, row in enumerate(records[:4]):
    fields = row["fields"]
    assert fields[0]["value"] == 0x80000008 and fields[1]["value"] == 1
    arg, = dynamic(fields)
    timer = arg["fields"]
    assert timer[0]["value"] == int(index in (0, 2)) and timer[2]["value"] == 0
    expected = [1, 0x80000000, 0x8000012C,
                0x80000000 if index == 0 else 0x8000012C,
                0x8000012C if index == 0 else 0x80000000, 0x80000000, 0]
    assert [f["value"] for f in timer[1]["value"]] == expected
assert records[1]["payload"] == records[3]["payload"]
a, b = (bytes.fromhex(r["payload"]) for r in records[1:3])
changed = [i for i in range(records[1]["bits"])
           if ((a[i // 8] ^ b[i // 8]) >> (7 - i % 8)) & 1]
assert len(changed) == 1
cleanup = records[-1]["fields"]
assert cleanup[0]["value"] == 0x80000009 and cleanup[1]["value"] == 0
assert list(dynamic(cleanup)) == []
result = dict(status="offline actual-writer/native prerequisite only", elf=str(elf),
              elf_sha256=elf_sha, log_sha256=hashlib.sha256(log.read_bytes()).hexdigest(),
              records=records, measured_changed_bits=changed, A2_exact=True,
              cleanup="Original outer/argument semantics restored, Generation7→8 setup and8→9 Restart cleanup; never rolled back.",
              limits=["Synthetic native-schema decode does not qualify loaded receiver or visible response.",
                      "No Timer scalar, Unknown20, outer Enabled or isolated kind20 acceptance."])
out = root / "pristine-native-proof008.json"
with out.open("x") as f:
    json.dump(result, f, indent=2)
    f.write("\n")
print(json.dumps(dict(path=str(out), sha256=hashlib.sha256(out.read_bytes()).hexdigest(), changed_bits=changed)))
