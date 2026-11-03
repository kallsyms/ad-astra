"""Decode synthetic real-writer F16 records with pristine native descriptors."""
import hashlib
import json
from pathlib import Path
import re
import sys

sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/environment-phase-only-source/tools")
from audit_guardian_dispatch import differences
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from verify_bubble_roundtrip import Bits


evidence = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/lifetime-phase-build-002")
assert json.loads((evidence / "focused-checks-receipt.json").read_text())["exit"] == 0
elf = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf")
elf_sha = hashlib.sha256(elf.read_bytes()).hexdigest()
assert elf_sha == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
records = []
for line in (evidence / "focused-checks.jsonl").read_text().splitlines():
    row = json.loads(line)
    match = re.search(r"synthetic actual-writer leg(\d) F16 bits=(\d+) hex=([0-9a-f]+);", row.get("Output", ""))
    if not match:
        continue
    leg, width, payload = int(match[1]), int(match[2]), match[3]
    bits = Bits(bytes.fromhex(payload))
    reset, present = bits.u(1), bits.u(1)
    assert present
    state = native.read(bits, 0x808008a3)
    assert bits.pos == width == 407
    records.append(dict(leg=leg, bits=width, hex=payload, reset=reset, present=present,
                        state=state, semantic_phase=state[0]["value"] - 1))
assert len(records) == 3 and [row["semantic_phase"] for row in records] == [3, 7, 3]
assert len({(row["reset"], row["present"]) for row in records}) == 1
assert records[0] == dict(records[2], leg=0)
delta = differences(records[0]["state"], records[1]["state"])
assert delta == [dict(path="$[0].value", reference=4, generated=8)]
a, b = (bytes.fromhex(row["hex"]) for row in records[:2])
changed = [bit for bit in range(407) if (a[bit // 8] >> (7 - bit % 8) & 1) != (b[bit // 8] >> (7 - bit % 8) & 1)]
assert changed == [2, 3]
proof = dict(
    status="passed synthetic actual-writer isolation prerequisite; not native gameplay",
    elf=str(elf), elf_sha256=elf_sha, schema="808008a3",
    test_log_sha256=hashlib.sha256((evidence / "focused-checks.jsonl").read_bytes()).hexdigest(),
    records=records, native_differences=delta, changed_bits=changed,
    full_A1_A2_identical=True,
    F17_scope="Actual-writer test asserts one F16/no F17 per serialized S05; this independent decoder verifies complete F16 payloads.",
    header="All three full F16 authorities have schema-reset=true. command.Restart=false is a separate server allocation control.",
    limits=["Synthetic server output, not native reception or rendering.",
            "Live original S05/F17 continuity and responsive A/B/A2 still required."],
)
path = evidence / "pristine-native-f16-proof.json"
with path.open("x") as output:
    json.dump(proof, output, indent=2)
    output.write("\n")
print(json.dumps(dict(status=proof["status"], elf_sha256=elf_sha,
                      proof_sha256=hashlib.sha256(path.read_bytes()).hexdigest(),
                      phases=[row["semantic_phase"] for row in records],
                      full_bits=[row["bits"] for row in records],
                      reset_flags=[row["reset"] for row in records],
                      differences=delta, changed_bits=changed), indent=2))
