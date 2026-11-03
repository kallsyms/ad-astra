"""Qualify original full native F17 from an immutable prefix before any setup."""

from pathlib import Path
import hashlib
import importlib.util
import json
import struct
import sys

sys.dont_write_bytecode = True
sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/environment-countdown6-source/tools")
from analyze_story_sensors import frames, sensor_records
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from verify_bubble_roundtrip import Bits

root = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/countdown6-002")
spec = importlib.util.spec_from_file_location("countdown_controls", "/home/nickgregory/d1-visual-semantics-20261026/environment/countdown6-controls-004.py")
controls = importlib.util.module_from_spec(spec)
spec.loader.exec_module(controls)
scope = controls.Trial().request("inspect-initial-native", "inspect")
assert scope["character_key"] == "200000000ef35ec8" and scope["catalog"] == "restoration"
assert scope["current"]["Index"] == 56 and "4786c0e0:17:2" not in scope["states"]
with (root / "server/initial-scope.json").open("x") as file:
    json.dump(scope, file, indent=2)
    file.write("\n")
trace = root / "server/traces-run-001/decrypted_bap.jsonl"
data = trace.read_bytes()
data = data[:data.rfind(b"\n") + 1]
prefix = root / "server/initial-native-trace-prefix.jsonl"
with prefix.open("xb") as file:
    file.write(data)
elf = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf")
assert hashlib.sha256(elf.read_bytes()).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
native = NativeSchemaReader(ElfImageClient(elf, 0x10000))


def field(value, offset):
    matches = [entry for entry in value if entry["offset"] == offset]
    assert len(matches) == 1 and matches[0]["present"]
    return matches[0]["value"]


rows = []
for connection, row in frames(prefix):
    payload = bytes.fromhex(row["payload_hex"])
    if row["id"] != 9 or len(payload) < 17 or int.from_bytes(payload[9:13], "big") != 5:
        continue
    assert len(payload) == 17 + int.from_bytes(payload[13:17], "big")
    stream = sensor_records(payload[17:], True)
    for record in stream["records"]:
        if (record["key"], record["variant"], record["index"]) != ("4786c0e0", 17, 2):
            continue
        bits = Bits(bytes.fromhex(record["payload_hex"]))
        reset, present = bits.u(1), bits.u(1)
        value = native.read(bits, 0x80800725) if present else None
        assert bits.pos == record["bits"]
        if not present:
            continue
        core = field(value, "0")
        timer = {name: field(core, offset) - 0x80000000 for offset, name in
                 [("4", "MinElapsedTicks"), ("8", "MaxElapsedTicks"), ("c", "ElapsedTicks"),
                  ("10", "RemainingTicks"), ("14", "SampleTick")]}
        timer.update(Running=bool(field(core, "0")), Rate=struct.unpack(">f", field(core, "18").to_bytes(4, "big"))[0],
                     Unknown1C=bool(field(value, "1c")), Unknown20=field(value, "20") - 0x80000000)
        assert record["bits"] == 228 and stream["epoch"] == 0
        assert timer == controls.ordinary_initial_timer()
        rows.append(dict(connection=connection, frame=row["frame_order"], time=row["frame_ts"],
                         context=row["context"], epoch=stream["epoch"], record=record,
                         reset=reset, native=value, timer=timer))
assert rows and len({row["connection"] for row in rows}) == 1
assert len({row["record"]["payload_hex"] for row in rows}) == 1
proof = dict(status="original initial native timer qualified; no setup publication", family=17, index=2,
             bits=228, timer=rows[-1]["timer"], character_key=scope["character_key"],
             current_index=56, session_id=scope["session_id"], trace_prefix_sha256=hashlib.sha256(data).hexdigest(),
             trace_prefix_bytes=len(data), scope=scope, records=rows,
             limit="Full emitted native state is distinct from absent server MissionAuthority; UI/owner qualification remains separate.")
with (root / "server/initial-native-qualification.json").open("x") as file:
    json.dump(proof, file, indent=2)
    file.write("\n")
print(json.dumps(dict(status=proof["status"], session=scope["session_id"], timer=proof["timer"],
                      frames=[row["frame"] for row in rows], prefix_sha256=proof["trace_prefix_sha256"])))
