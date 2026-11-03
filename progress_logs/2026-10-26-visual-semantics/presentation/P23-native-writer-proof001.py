#!/usr/bin/env python3
"""Independently decode the actual queued-writer F4 records with native schemas."""
import copy
import hashlib
import json
from pathlib import Path
import re
import sys

root, tool_root, elf = map(Path, sys.argv[1:4])
sys.path.insert(0, str(tool_root))
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits

elf_sha = hashlib.sha256(elf.read_bytes()).hexdigest()
assert elf_sha == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
reader = NativeSchemaReader(ElfImageClient(elf, 0x10000))
log = root / "focused001.stdout.jsonl"
records = []
for line in log.read_text().splitlines():
    event = json.loads(line)
    if event.get("Test") != "TestEnvironmentObjectTimerActualWriterSoleParentPair":
        continue
    match = re.search(r"object-timer-record action=(\w+) bits=(\d+) hex=([a-f0-9]+)", event.get("Output", ""))
    if not match:
        continue
    action, width, payload = match.groups()
    bits = Bits(bytes.fromhex(payload))
    reset, authority = bits.u(1), bits.u(1)
    fields = reader.read(bits, 0x808007D9)
    sense = bits.u(1)
    assert authority == 1 and sense == 0 and bits.pos == int(width)
    padding = len(bytes.fromhex(payload)) * 8 - bits.pos
    assert 0 <= padding < 8 and bits.u(padding) == 0
    records.append(dict(action=action, bits=int(width), payload=payload, reset=reset,
                        authority=authority, sense=sense, padding=padding, fields=fields))
assert [row["action"] for row in records] == ["setup_u", "b", "cleanup"]


def arguments(value):
    if isinstance(value, dict):
        if value.get("handle") == "808027e9":
            yield value
        for child in value.values():
            yield from arguments(child)
    elif isinstance(value, list):
        for child in value:
            yield from arguments(child)


for row, elapsed, remaining in zip(records[:2], (0, 300), (300, 0)):
    assert row["fields"][0]["value"] == 0x80000008 and row["fields"][1]["value"] == 1
    timer, = arguments(row["fields"])
    assert timer["fields"][0]["value"] == 1 and timer["fields"][2]["value"] == 0
    assert [field["value"] for field in timer["fields"][1]["value"]] == [
        1, 0x80000000, 0x8000012C, 0x80000000 + elapsed,
        0x80000000 + remaining, 0x80000000, 0]
expected = copy.deepcopy(records[0]["fields"])
timer, = arguments(expected)
timer["fields"][1]["value"][3]["value"] = 0x8000012C
timer["fields"][1]["value"][4]["value"] = 0x80000000
assert expected == records[1]["fields"], "An additional native field changed"
assert records[0]["bits"] == records[1]["bits"]
a, b = (bytes.fromhex(row["payload"]) for row in records[:2])
changed = [bit for bit in range(records[0]["bits"])
           if (a[bit // 8] ^ b[bit // 8]) & (1 << (7 - bit % 8))]
cleanup = records[2]
assert cleanup["fields"][0]["value"] == 0x80000009 and cleanup["fields"][1]["value"] == 0
assert list(arguments(cleanup["fields"])) == []
result = dict(status="pass", scope="Offline actual queued-writer/native-schema prerequisite only",
              elf_sha256=elf_sha, log_sha256=hashlib.sha256(log.read_bytes()).hexdigest(),
              records=records, changed_bits=changed,
              pair_only=True, inner_Enabled_held=True,
              cleanup="Original F4 semantics restored with Generation7→8 setup and8→9 cleanup; no rollback",
              live_or_visible_result=False)
output = root / "native-writer-proof001.json"
with output.open("x") as stream:
    json.dump(result, stream, indent=2)
    stream.write("\n")
print(json.dumps(dict(status="pass", path=str(output), changed_bits=changed,
                     sha256=hashlib.sha256(output.read_bytes()).hexdigest())))
