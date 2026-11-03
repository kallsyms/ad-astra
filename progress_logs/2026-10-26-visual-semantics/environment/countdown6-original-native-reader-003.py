"""Decode the closed Countdown6 originals with pristine native descriptors."""

import hashlib
import json
from pathlib import Path
import sys

sys.dont_write_bytecode = True
sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/environment-countdown6-source/tools")
from analyze_story_sensors import frames, sensor_records
from audit_guardian_dispatch import differences
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from verify_bubble_roundtrip import Bits

root = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/countdown6-002")
trace = root / "server/traces-run-001/decrypted_bap.jsonl"
elf = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf")
elf_sha = hashlib.sha256(elf.read_bytes()).hexdigest()
assert elf_sha == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
records, streams = [], {}
for connection, row in frames(trace):
    payload = bytes.fromhex(row["payload_hex"])
    if row["id"] != 9 or len(payload) < 17 or int.from_bytes(payload[9:13], "big") != 5:
        continue
    assert len(payload) == 17 + int.from_bytes(payload[13:17], "big")
    stream = sensor_records(payload[17:], True)
    streams[row["frame_order"]] = stream["records"]
    for record in stream["records"]:
        if record["key"] != "4786c0e0" or record["variant"] not in (15, 16, 17):
            continue
        schema = {15: 0x808008D0, 16: 0x808008A3, 17: 0x80800725}[record["variant"]]
        bits = Bits(bytes.fromhex(record["payload_hex"]))
        reset, present = bits.u(1), bits.u(1)
        state = native.read(bits, schema) if present else None
        assert bits.pos == record["bits"]
        records.append(dict(connection=connection, frame=row["frame_order"], time=row["frame_ts"],
                            context=row["context"], epoch=stream["epoch"], sequence=stream["sequence"],
                            record=record, schema=f"{schema:08x}", reset=reset, present=present, native=state,
                            semantic_phase=state[0]["value"] - 1 if state and record["variant"] == 16 else None))

cases = [
    ("setup", "ENV-COUNTDOWN6-001-setup"),
    ("A", "ENV-COUNTDOWN6-001-A-control3"),
    ("B", "ENV-COUNTDOWN6-001-B-countdown6"),
    ("A2", "ENV-COUNTDOWN6-001-A2-playing3"),
    ("cleanup-life", "ENV-COUNTDOWN6-CLEANUP-001-cleanup-life-original"),
    ("cleanup-timer", "ENV-COUNTDOWN6-CLEANUP-001-cleanup-timer-inactive"),
]
joins = []
for label, case_id in cases:
    receipt = json.loads((root / "server" / (case_id + ".receipt.json")).read_text())
    assert receipt["status"] == "written"
    assert receipt["binary_sha256"] == "8c6fbcf2c6dd6385fc22b412cbaad3469b93ef3bb04f93769db7a8de3d2471ae"
    start, finish = receipt["started_unix_milli"] / 1000, receipt["finished_unix_milli"] / 1000
    actual = [row for row in records if start - .005 <= row["time"] <= finish + .005]
    wanted = 17 if label == "cleanup-timer" else 16
    target = [row for row in actual if row["record"]["variant"] == wanted and row["present"]]
    assert len(target) == 1, (case_id, len(target))
    joins.append(dict(label=label, case_id=case_id, started=start, finished=finish, records=actual, target=target[0]))

a, b, a2 = [joins[index]["target"] for index in (1, 2, 3)]
assert [row["semantic_phase"] for row in (a, b, a2)] == [3, 6, 3]
assert a["record"]["payload_hex"] == a2["record"]["payload_hex"]
assert all(row["record"]["bits"] == 407 for row in (a, b, a2))
assert len({(row["connection"], row["epoch"], row["reset"], row["present"]) for row in (a, b, a2)}) == 1
delta = differences(a["native"], b["native"])
assert delta == [dict(path="$[0].value", reference=4, generated=7)]
ab, bb = [bytes.fromhex(row["record"]["payload_hex"]) for row in (a, b)]
changed = [bit for bit in range(407) if (ab[bit // 8] >> (7 - bit % 8) & 1) != (bb[bit // 8] >> (7 - bit % 8) & 1)]
assert changed == [4, 5]
timer_during = [row for row in records if a["time"] <= row["time"] <= a2["time"] and row["record"]["variant"] == 17]
assert timer_during == []
setup_timers = [row for row in joins[0]["records"] if row["record"]["variant"] == 17 and row["present"]]
assert len(setup_timers) == 1
core = setup_timers[0]["native"][0]["value"]
assert [(field["offset"], field["value"]) for field in core] == [
    ("0", 0), ("4", 0x80000000), ("8", 0x8000012C), ("c", 0x80000000),
    ("10", 0x8000012C), ("14", 0x80000000), ("18", 0x3F800000),
]
assert [(field["offset"], field["value"]) for field in setup_timers[0]["native"][1:]] == [("1c", 0), ("20", 0x80000000)]
initial_timers = [row for row in records if row["time"] < joins[0]["started"] and row["record"]["variant"] == 17 and row["present"]]
assert initial_timers and len({row["record"]["payload_hex"] for row in initial_timers}) == 1
original_lives = [row for row in records if row["time"] < joins[0]["started"] and row["record"]["variant"] == 16 and row["semantic_phase"] == 3]
assert original_lives
assert joins[4]["target"]["record"]["payload_hex"] == original_lives[-1]["record"]["payload_hex"]
timer_cleanup = joins[5]["target"]
assert timer_cleanup["native"] == initial_timers[-1]["native"]
assert timer_cleanup["record"]["bits"] == initial_timers[-1]["record"]["bits"] == 228
assert initial_timers[-1]["reset"] == 1 and timer_cleanup["reset"] == 0
initial_bytes = bytes.fromhex(initial_timers[-1]["record"]["payload_hex"])
cleanup_bytes = bytes.fromhex(timer_cleanup["record"]["payload_hex"])
timer_cleanup_bits = [bit for bit in range(228) if (initial_bytes[bit // 8] >> (7 - bit % 8) & 1) != (cleanup_bytes[bit // 8] >> (7 - bit % 8) & 1)]
assert timer_cleanup_bits == [0]
clocks = []
for lifetime in (a, b, a2):
    other = [row for row in streams[lifetime["frame"]] if row["variant"] != 16]
    assert len(other) == 1 and (other[0]["key"], other[0]["variant"], other[0]["index"], other[0]["bits"]) == ("4786c0e0", 15, 0, 41)
    clock = next(row for row in records if row["frame"] == lifetime["frame"] and row["record"]["variant"] == 15)
    assert [field["present"] for field in clock["native"]] == [False, False, False, False, False, True]
    reference = clock["native"][-1]["value"]
    assert reference[0]["present"] and not reference[1]["present"]
    clocks.append(dict(frame=clock["frame"], time=clock["time"], ticks=reference[0]["value"] - 0x80000000,
                       record=clock["record"], native=clock["native"]))

proof = dict(status="closed original native Phase3/6/3 isolation verified; visual scope awaits root review",
             trace=str(trace), trace_sha256=hashlib.sha256(trace.read_bytes()).hexdigest(), trace_bytes=trace.stat().st_size,
             elf_sha256=elf_sha, records=records, case_joins=joins, native_differences=delta, changed_bits=changed,
             full_A1_A2_identical=True, setup_timer=setup_timers[0], no_F17_during_measured_block=True,
             ordinary_F15_clock_covariate=clocks, original_full_F16_restored=True, original_F17_authority_fields_restored=True, F17_cleanup_reset_change=dict(initial=1, cleanup=0, changed_bits=timer_cleanup_bits),
             limits=["Paused positive F17 is disclosed fixed setup, not a timer Running/Rate/duration result.",
                     "Each live measured S05 also carries the ordinary sparse F15 clock; it is not the F17 timer clock.",
                     "Native descriptor decoding verifies complete emitted authority; no direct guest F16/F17 read is claimed.",
                     "Initial F17 has reset1; ordinary typed cleanup has reset0. All228-bit authority fields match; only record bit0 differs.",
                     "No earned completion, reward, exact retail timing, or pixel-perfect renderer restoration claim."])
target = root / "server/native-phase-proof.json"
with target.open("x") as file:
    json.dump(proof, file, indent=2)
    file.write("\n")
print(json.dumps(dict(status=proof["status"], trace_sha256=proof["trace_sha256"], trace_bytes=proof["trace_bytes"],
                      proof_sha256=hashlib.sha256(target.read_bytes()).hexdigest(), decoded_records=len(records),
                      joins=[dict(label=row["label"], frame=row["target"]["frame"], time=row["target"]["time"],
                                  bits=row["target"]["record"]["bits"], phase=row["target"]["semantic_phase"]) for row in joins],
                      F15_ticks=[row["ticks"] for row in clocks], changed_bits=changed, native_differences=delta,
                      no_F17_during_block=True, original_F16_record_restored=True, original_F17_fields_restored=True, F17_cleanup_reset_bits=timer_cleanup_bits)))
