#!/usr/bin/env python3
"""Freeze existing build4 evidence; this script never controls the live client."""

import copy
import hashlib
import json
from pathlib import Path
import subprocess
import sys

sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/source/tools")
from analyze_story_sensors import frames, sensor_records
from encounter_workbench import squad_authority
from offline_actor_record import schema_fields
from verify_bubble_roundtrip import Bits

ROOT = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001")
TRACE = ROOT / "presentation-window/PRES-LAIR-F32-count-001/trace-snapshot.jsonl"
OUT = ROOT / "bundles/f1-reallocation-build4"
OUT.mkdir(exist_ok=True)


def save(name, value):
    (OUT / name).write_text(json.dumps(value, indent=2) + "\n")


receipts = [json.loads(line) for line in (ROOT / "probe/receipts.jsonl").read_text().splitlines()]
case_ids = ["b4-f1-realloc-empty-qualification", "b4-f1-realloc-positive-restoration"]
rows = []
state = {}
for connection, row in frames(TRACE):
    if connection != 1 or row["id"] != 9:
        continue
    packet = bytes.fromhex(row["payload_hex"])
    if len(packet) < 17 or int.from_bytes(packet[9:13], "big") != 5:
        continue
    stream = sensor_records(packet[17:], True)
    for record in stream["records"]:
        if (record["key"], record["variant"], record["index"]) != ("4c63792c", 1, 24):
            continue
        state = squad_authority(record, state)
        reader = Bits(bytes.fromhex(record["payload_hex"]))
        reset, present = bool(reader.u(1)), bool(reader.u(1))
        fields = schema_fields(reader, 0x8080071E) if present else None
        rows.append(dict(connection=connection, original_frame=row, epoch=stream["epoch"],
                         sensor_sequence=stream["sequence"], raw_packet_hex=packet.hex(),
                         selected_response_body_hex=packet[17:].hex(), record=record,
                         authority_fields=fields, authority_reset=reset,
                         retained_authority=dict(state)))
save("original-s05.json", rows)
joined = []
for case_id in case_ids:
    receipt = next(r for r in receipts if r.get("case_id") == case_id and r.get("status") == "written")
    result = receipt["result"]
    matches = [r for r in rows if r["epoch"] == result["epoch"]
               and r["sensor_sequence"] == result["sensor_sequence_after"]
               and r["record"]["bits"] == result["committed_record_bits"]
               and r["record"]["payload_hex"] == result["committed_record_hex"]]
    assert len(matches) == 1, (case_id, len(matches))
    joined.append(dict(case_id=case_id, receipt=receipt, original=matches[0]))
save("joined-publications.json", joined)
fields = [copy.deepcopy(r["original"]["authority_fields"]) for r in joined]
for field_set in fields:
    for index in (3, 5):
        field_set[index]["value"] = "disclosed companion change"
assert fields[0] == fields[1], "Uncontrolled native authority field"
inspector = "/home/nickgregory/d1-visual-semantics-20261026/actors/bin/d1-sensor-inspect"
with (OUT / "original-c06.json").open("wb") as stream:
    subprocess.run([inspector, "-input", str(TRACE), "-conn", "1", "-key", "4c63792c",
                    "-variant", "1", "-index", "24", "-history"], check=True, stdout=stream)
feedback = json.loads((OUT / "original-c06.json").read_text())
assert not feedback["failures"]
samples = json.loads((ROOT / "probe/b4-f1-reallocation-tape/samples.json").read_text())
old_samples = json.loads((ROOT / "probe/b4-f1-realloc-old-native.json").read_text())
empty_samples = json.loads((ROOT / "probe/b4-f1-realloc-empty-native.json").read_text())
old = old_samples[-1] if isinstance(old_samples, list) else old_samples
empty = empty_samples[-1] if isinstance(empty_samples, list) else empty_samples
old_handles = {t["actor_handle"] for t in old["targets"]}
assert old["member_count"] == 5 and empty["member_count"] == 0
new_handles = {t["actor_handle"] for t in samples[0]["native"]["targets"]}
assert old_handles.isdisjoint(new_handles)
for sample in samples:
    assert sample["native"]["member_count"] == 5
    assert {t["actor_handle"] for t in sample["native"]["targets"]} == new_handles
    image = ROOT / "probe/b4-f1-reallocation-tape" / Path(sample["screenshot"]).name
    assert hashlib.sha256(image.read_bytes()).hexdigest() == sample["screenshot_sha256"]
manifest = dict(status="scoped_positive_restoration_for_root_review", whole_domain_complete=False,
                trace_snapshot=str(TRACE), source_trace_sha256=hashlib.sha256(TRACE.read_bytes()).hexdigest(),
                connection=1, actual_publication_joins=2, old_handles=sorted(old_handles),
                new_handles=sorted(new_handles), native_counts=[5, 0, [s["native"]["member_count"] for s in samples]],
                tape="probe/b4-f1-reallocation-tape", companion_changes=["DesiredMemberCounts", "Generation"],
                limit="Positive restoration uses fresh generation and restored quota together. Earlier one-field contrasts establish their scoped distinction; this is not a new isolated count contrast or proof of death.")
save("manifest.json", manifest)
print(json.dumps(manifest, indent=2))
