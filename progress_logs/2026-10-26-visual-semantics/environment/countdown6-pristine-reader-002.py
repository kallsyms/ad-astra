"""Independently decode synthetic actual-writer output before a private build."""

import hashlib
import json
from pathlib import Path
import re
import sys

sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/environment-countdown6-source/tools")
from audit_guardian_dispatch import differences
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from verify_bubble_roundtrip import Bits

root = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/countdown6-build-001")
elf = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf")
elf_sha = hashlib.sha256(elf.read_bytes()).hexdigest()
assert elf_sha == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
lifetimes, timers = [], []
log = root / "focused-checks.jsonl"
for line in log.read_text().splitlines():
    output = json.loads(line).get("Output", "")
    match = re.search(r"synthetic Countdown6 (leg(\d) F16|setup F17) bits=(\d+) hex=([0-9a-f]+);", output)
    if not match:
        continue
    label, leg, width, payload = match.groups()
    bits = Bits(bytes.fromhex(payload))
    reset, present = bits.u(1), bits.u(1)
    assert present
    timer = label == "setup F17"
    fields = native.read(bits, 0x80800725 if timer else 0x808008A3)
    assert bits.pos == int(width) == (228 if timer else 407)
    record = dict(label=label, bits=int(width), hex=payload, reset=reset, fields=fields)
    (timers if timer else lifetimes).append(record)
assert len(timers) == 1 and len(lifetimes) == 3
core = timers[0]["fields"][0]["value"]
assert [(f["offset"], f["value"]) for f in core] == [
    ("0", 0), ("4", 0x80000000), ("8", 0x8000012C), ("c", 0x80000000),
    ("10", 0x8000012C), ("14", 0x80000000), ("18", 0x3F800000),
]
assert [(f["offset"], f["value"]) for f in timers[0]["fields"][1:]] == [("1c", 0), ("20", 0x80000000)]
assert [row["fields"][0]["value"] - 1 for row in lifetimes] == [3, 6, 3]
assert lifetimes[0] == dict(lifetimes[2], label="leg0 F16")
delta = differences(lifetimes[0]["fields"], lifetimes[1]["fields"])
assert delta == [dict(path="$[0].value", reference=4, generated=7)]
a, b = [bytes.fromhex(row["hex"]) for row in lifetimes[:2]]
changed = [bit for bit in range(407) if (a[bit // 8] >> (7 - bit % 8) & 1) != (b[bit // 8] >> (7 - bit % 8) & 1)]
assert changed == [4, 5]
proof = dict(status="synthetic actual-writer prerequisite only; no native rendering result",
             elf=str(elf), elf_sha256=elf_sha, log_sha256=hashlib.sha256(log.read_bytes()).hexdigest(),
             setup_timer=timers[0], lifetime_records=lifetimes, differences=delta, changed_bits=changed,
             limits=["Actual-writer tests separately require no F17 in measured batches and unchanged retained F17.",
                     "Paused positive timer is disclosed setup, distinct from the historical running countdown.",
                     "No live result or final UI binding follows from this synthetic decode."])
destination = root / "pristine-native-proof.json"
with destination.open("x") as file:
    json.dump(proof, file, indent=2)
    file.write("\n")
print(json.dumps(dict(status=proof["status"], sha256=hashlib.sha256(destination.read_bytes()).hexdigest())))
