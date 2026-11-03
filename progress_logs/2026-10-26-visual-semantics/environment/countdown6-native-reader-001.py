"""Read only F16/F17 from the recovered closed Cerberus trace, never PINE."""

import hashlib
import json
from pathlib import Path
import struct
import sys

sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/environment-source/tools")
from analyze_story_sensors import frames, sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits

root = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/countdown-phase6-source-001")
trace = root / "original-decrypted_bap.jsonl"
elf = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf")
trace_sha = hashlib.sha256(trace.read_bytes()).hexdigest()
elf_sha = hashlib.sha256(elf.read_bytes()).hexdigest()
assert trace_sha == "17c666671a752385d1a31f22dfaf2c3951ddb631911ded73ccdafa1ef517df3c"
assert elf_sha == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
native = NativeSchemaReader(ElfImageClient(elf, 0x10000))


def field(value, offset):
    matches = [entry for entry in value if entry["offset"] == offset]
    assert len(matches) == 1
    return matches[0]["value"] if matches[0]["present"] else None


rows = []
for connection, row in frames(trace):
    payload = bytes.fromhex(row["payload_hex"])
    if row["id"] != 9 or len(payload) < 17 or int.from_bytes(payload[9:13], "big") != 5:
        continue
    assert len(payload) == 17 + int.from_bytes(payload[13:17], "big")
    stream = sensor_records(payload[17:], include_payload=True)
    for record in stream["records"]:
        family = record["variant"]
        if family not in (16, 17):
            continue
        bits = Bits(bytes.fromhex(record["payload_hex"]))
        reset, present = bits.u(1), bits.u(1)
        value = native.read(bits, 0x808008A3 if family == 16 else 0x80800725) if present else None
        # F16/F17 end after authority. They have no F4 trailing sense bit.
        assert bits.pos == record["bits"]
        item = dict(connection=connection, frame=row["frame_order"], time=row["frame_ts"],
                    context=row["context"], family=family, index=record["index"], key=record["key"],
                    bits=record["bits"], reset=reset, authority_present=present,
                    record_payload_hex=record["payload_hex"], native=value)
        if value and family == 16:
            item["semantic"] = dict(phase=field(value, "0") - 1,
                                    phase_index=field(value, "4") - 0x80000000,
                                    phase_hash=field(value, "8"), map_bubble=field(value, "c") - 0x80000000)
        if value and family == 17:
            core = field(value, "0")
            names = [("0", "running"), ("4", "minimum_elapsed_ticks"), ("8", "maximum_elapsed_ticks"),
                     ("c", "elapsed_ticks"), ("10", "remaining_ticks"), ("14", "sample_tick"), ("18", "rate_raw")]
            item["semantic"] = {name: field(core, offset) if offset in ("0", "18") else field(core, offset) - 0x80000000
                                for offset, name in names}
            item["semantic"]["rate_float"] = struct.unpack(">f", field(core, "18").to_bytes(4, "big"))[0]
        rows.append(item)

assert len(rows) == 39
assert hashlib.sha256(trace.read_bytes()).hexdigest() == trace_sha
output = dict(trace=str(trace), trace_sha256=trace_sha, elf=str(elf), elf_sha256=elf_sha, records=rows)
encoded = (json.dumps(output, indent=2) + "\n").encode()
destination = root / "native-lifetime-timer-all-records.json"
if destination.exists():
    assert destination.read_bytes() == encoded
else:
    with destination.open("xb") as file:
        file.write(encoded)
print(json.dumps(dict(records=len(rows), output=str(destination), sha256=hashlib.sha256(encoded).hexdigest())))
