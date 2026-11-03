"""Read original closed Phase002 packets with the pristine native schema."""
import hashlib
import json
from pathlib import Path
import sys

sys.dont_write_bytecode = True
sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/environment-phase-only-source/tools")
from analyze_story_sensors import frames, sensor_records
from audit_guardian_dispatch import differences
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from verify_bubble_roundtrip import Bits


root = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/lifetime-phase-002")
trace = root / "server/traces-run-001/decrypted_bap.jsonl"
elf = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf")
elf_sha = hashlib.sha256(elf.read_bytes()).hexdigest()
assert elf_sha == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
records = []
streams = {}
for connection, row in frames(trace):
    if row["id"] != 9:
        continue
    payload = bytes.fromhex(row["payload_hex"])
    if len(payload) < 17 or int.from_bytes(payload[9:13], "big") != 5:
        continue
    assert len(payload) == 17 + int.from_bytes(payload[13:17], "big")
    stream = sensor_records(payload[17:], True)
    streams[row["frame_order"]] = stream["records"]
    for record in stream["records"]:
        if record["key"] != "4786c0e0" or record["variant"] not in (16, 17):
            continue
        schema = 0x808008a3 if record["variant"] == 16 else 0x80800725
        bits = Bits(bytes.fromhex(record["payload_hex"]))
        reset, present = bits.u(1), bits.u(1)
        state = native.read(bits, schema) if present else None
        assert bits.pos == record["bits"]
        records.append(dict(connection=connection, frame=row["frame_order"], time=row["frame_ts"],
                            context=row["context"], epoch=stream["epoch"], sequence=stream["sequence"],
                            record_count=len(stream["records"]), record=record, schema=f"{schema:08x}",
                            reset=reset, present=present, native=state,
                            semantic_phase=state[0]["value"] - 1 if state and record["variant"] == 16 else None))

joins = []
for label in ("setup-life-playing", "A-control3", "B-results7", "A2-playing3", "cleanup-life-original"):
    case = "ENV-LIFETIME-PHASE-002-" + label
    receipt = json.loads((root / "server" / (case + ".receipt.json")).read_text())
    assert receipt["status"] == "written"
    assert receipt["binary_sha256"] == "40df8a07a3414c909d78c85dc0db19415b76dd85e7068c4ce5e5bf19a4dd46f7"
    low, high = receipt["started_unix_milli"] / 1000 - .005, receipt["finished_unix_milli"] / 1000 + .005
    actual = [row for row in records if low <= row["time"] <= high and row["record"]["variant"] == 16 and row["present"]]
    assert len(actual) == 1, (case, len(actual))
    joins.append(dict(case_id=case, started=low + .005, finished=high - .005, actual=actual[0]))

a, b, a2 = [joins[index]["actual"] for index in (1, 2, 3)]
assert [row["semantic_phase"] for row in (a, b, a2)] == [3, 7, 3]
assert a["record"]["payload_hex"] == a2["record"]["payload_hex"]
assert all(row["record"]["bits"] == 407 and row["record_count"] == 2 for row in (a, b, a2))
assert len({(row["connection"], row["epoch"], row["reset"], row["present"]) for row in (a, b, a2)}) == 1
delta = differences(a["native"], b["native"])
assert delta == [dict(path="$[0].value", reference=4, generated=8)]
ab, bb = (bytes.fromhex(row["record"]["payload_hex"]) for row in (a, b))
changed = [bit for bit in range(407) if (ab[bit // 8] >> (7 - bit % 8) & 1) != (bb[bit // 8] >> (7 - bit % 8) & 1)]
assert changed == [2, 3]
clocks = []
for row in (a, b, a2):
    packet = streams[row["frame"]]
    assert len(packet) == 2
    other = [item for item in packet if item["variant"] != 16]
    assert len(other) == 1
    record = other[0]
    assert (record["key"], record["variant"], record["index"], record["bits"]) == ("4786c0e0", 15, 0, 41)
    bits = Bits(bytes.fromhex(record["payload_hex"]))
    reset, present = bits.u(1), bits.u(1)
    state = native.read(bits, 0x808008d0)
    assert bits.pos == 41 and not reset and present
    assert [field["present"] for field in state] == [False, False, False, False, False, True]
    clock = state[-1]["value"]
    assert clock[0]["present"] and not clock[1]["present"]
    clocks.append(dict(frame=row["frame"], time=row["time"], ticks=clock[0]["value"] - 0x80000000,
                       schema="808008d0", record=record, native=state))
for before, after in zip(clocks, clocks[1:]):
    assert after["ticks"] > before["ticks"]
    assert abs((after["ticks"] - before["ticks"]) - 10 * (after["time"] - before["time"])) < 2
timer_during = [row for row in records if joins[0]["started"] <= row["time"] <= joins[-1]["finished"] and row["record"]["variant"] == 17]
assert timer_during == []
initial_timer = [row for row in records if row["record"]["variant"] == 17 and row["present"]]
assert len(initial_timer) == 2 and initial_timer[0]["native"] == initial_timer[1]["native"]
original_playing = [row for row in records if row["record"]["variant"] == 16 and row["time"] < joins[0]["started"] and row["semantic_phase"] == 3][-1]
assert original_playing["record"]["payload_hex"] == joins[-1]["actual"]["record"]["payload_hex"]

result = dict(status="original native packets satisfy isolated Phase3/7/3 prerequisite; rendering independently reviewed",
              trace=str(trace), trace_sha256=hashlib.sha256(trace.read_bytes()).hexdigest(), trace_bytes=trace.stat().st_size,
              elf_sha256=elf_sha, records=records, case_joins=joins, native_differences=delta,
              changed_bits=changed, full_A1_A2_identical=True, each_measured_S05_only_one_F16=True,
              ordinary_F15_clock_covariate=clocks,
              no_F17_from_setup_through_cleanup=True, initial_F17_identical=True,
              original_full_F16_restored=True,
              limits=["Native descriptor decode and wire emission; not a PINE read of retained F16.",
                      "Initial emitted F17 is distinct from absent server MissionAuthority.",
                      "Each live measured S05 additionally contains only the ordinary sparse F15 tick progression; synthetic preflight had an inactive gameplay clock.",
                      "No earned completion, reward, native timer necessity, or other Phase value claim."])
target = root / "server/native-phase-proof.json"
with target.open("x") as output:
    json.dump(result, output, indent=2)
    output.write("\n")
print(json.dumps(dict(status=result["status"], trace_sha256=result["trace_sha256"], trace_bytes=result["trace_bytes"],
                      proof_sha256=hashlib.sha256(target.read_bytes()).hexdigest(),
                      joins=[{key: row["actual"][key] for key in ("frame", "time", "epoch", "sequence", "semantic_phase")} for row in joins],
                      differences=delta, changed_bits=changed, no_F17=True, original_restored=True,
                      F15_ticks=[row["ticks"] for row in clocks]), indent=2))
