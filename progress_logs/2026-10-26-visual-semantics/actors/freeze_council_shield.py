#!/usr/bin/env python3
"""Seal the stopped Council target appearance case from original wire and images."""
import hashlib
import json
from pathlib import Path
import shutil
import sys

ROOT = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001")
OUT = ROOT / "bundles/f4-council-shield001"
PROBE = ROOT / "probe/f4-council-shield001"
sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/source/tools")
from analyze_story_sensors import frames, sensor_records


def save(name, value):
    with (OUT / name).open("x") as output:
        json.dump(value, output, indent=2)
        output.write("\n")


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


trace = OUT / "trace-snapshot.jsonl"
closure = json.loads((OUT / "closure.json").read_text())
assert digest(trace) == closure["closed_trace_sha256"]
rows = []
all_publications = []
for connection, frame in frames(trace):
    if frame["id"] != 9 or frame["direction"] != "server_to_client":
        continue
    packet = bytes.fromhex(frame["payload_hex"])
    if len(packet) < 17 or int.from_bytes(packet[9:13], "big") != 5:
        continue
    selected = sensor_records(packet[17:], True)
    targets = [r for r in selected["records"] if (r["key"], r["variant"], r["index"]) == ("f8b8a075", 4, 8)]
    if targets:
        all_publications.append({"connection": connection, "original_frame": frame,
            "selected": selected, "selected_response_body_hex": packet[17:].hex()})
        for record in targets:
            rows.append({"connection": connection, "original_frame": frame,
                "epoch": selected["epoch"], "sensor_sequence": selected["sequence"],
                "record": record, "selected_response_body_hex": packet[17:].hex()})
authority_rows = [r for r in rows if r["record"]["bits"] > 3]
assert len(rows) == 7 and len(authority_rows) == 4 and {r["connection"] for r in rows} == {1}
save("original-s05.json", rows)
save("all-original-publications.json", all_publications)
joined = []
for phase in ("CONTROL", "OPPOSITE", "RESTORE"):
    receipt = json.loads((PROBE / f"F4-SIDE-{phase}-PUBLISH-001.json").read_text())
    result = receipt["result"]
    actual = [r for r in rows if r["epoch"] == result["epoch"] and r["sensor_sequence"] == result["sensor_sequence_after"]]
    assert len(actual) == 1
    record = actual[0]["record"]
    transmitted = bytes.fromhex(record["payload_hex"])
    rebuilt = bytes.fromhex(result["committed_record_hex"])
    assert record["bits"] == result["committed_record_bits"]
    assert len(transmitted) == len(rebuilt) and transmitted[1:] == rebuilt[1:] and transmitted[0] & 0x7f == rebuilt[0] & 0x7f
    joined.append({"phase": phase.lower(), "receipt": receipt, "original": actual[0],
                   "actual_reset": bool(transmitted[0] & 0x80),
                   "receipt_reencode_is_not_wire_evidence": True})
save("joined-publications.json", joined)

a = json.loads((PROBE / "F4-COUNCIL-INSPECT-001.json").read_text())["result"]
b = json.loads((PROBE / "F4-COUNCIL-INSPECT-FINAL-001.json").read_text())["result"]
assert all(a[k] == b[k] for k in ("session_id", "current", "epoch", "occurrence", "generation", "catalog", "activity"))
changed = sorted(k for k in set(a["states"]) | set(b["states"]) if a["states"].get(k) != b["states"].get(k))
assert changed == ["24c67333:15:0", "f8b8a075:4:8"]
normalized = json.loads(json.dumps(b["states"]["f8b8a075:4:8"]))
normalized["arguments"][0]["fields"]["field6"] = 1
assert normalized == a["states"]["f8b8a075:4:8"]
save("authority-diff.json", {"before": a, "after": b, "changed_keys": changed,
    "actor_device_authority_delta": "Only source8 channel2 revision1→4 after target restoration; all other actor/device authority states equal.",
    "covariate": "Normal F15 co-publication/state update is preserved in full, not suppressed or treated as an isolated target field."})

report = json.loads((OUT / "decoded-c06.json").read_text())
assert not report.get("failures")
changes = [r for r in report["changes"] if r["record"]["sensor"]["index"] == 8]
assert len(changes) == 4
for revision, row in enumerate(changes, 1):
    record = row["record"]
    assert record["state"] == 1 and record["enabled"] is True
    value, = record["values"]
    assert value["schema"] == 0x80802A74
    assert value["integers"] == [1, 0, 0, 0, revision, 0]
    assert value["reals"] == [1, 0, 0 if revision == 3 else 1]
lines = trace.read_text().splitlines()
save("original-c06.json", [{"line": r["line"], "original_frame": json.loads(lines[r["line"]-1]), "decoded_change": r} for r in changes])
phases = ["A-baseline", "A-control-revision2", "B-target0-revision3", "C-restored-target1-revision4"]
first_pose = None
representatives = []
for phase, revision, target, frame_index in zip(phases, (1, 2, 3, 4), (1, 1, 0, 1), (2, 2, 2, 0)):
    samples = json.loads((PROBE / phase / "samples.json").read_text())
    assert len(samples) == 4
    for sample in samples:
        assert digest(PROBE / phase / sample["image"]) == sample["sha256"]
        for side in ("before", "after"):
            bracket = sample[side]
            pose = {k: bracket["player"][k] for k in ("position", "head_position", "quaternion", "angles")}
            if first_pose is None:
                first_pose = pose
            assert pose == first_pose
            native = bracket["native"]
            assert bracket["guardian"] == 821788672 and native["target"]["entity_handle"] == "78fb8004" and native["device_handle"] == 1643825768
            assert native["resource"]["auth_generation"] == 1 and native["resource"]["enabled"] == 1
            for observation in native["observations"]:
                expected = [(1, 1, 1, 0), (0, 0, 0, 0), (target, target, revision, 0)]
                assert [(c["current"], c["target"], c["revision_raw"], c["immediate_revision_raw"]) for c in observation["channels"]] == expected
    sample = samples[frame_index]
    source = PROBE / phase / sample["image"]
    name = f"representative-{phase}.png"
    shutil.copy2(source, OUT / name)
    representatives.append({"phase": phase, "source_original": str(source), "bundle_original": name,
                            "sha256": digest(source), "sample": sample})
save("representative-brackets.json", representatives)
for name in ("F4-COUNCIL-INSPECT-001.json", "F4-COUNCIL-INSPECT-FINAL-001.json", "reader-qualification-failure001.json", "native-catalog-side001.json"):
    shutil.copy2(PROBE / name, OUT / name)
ledger = []
for path in sorted(OUT.iterdir()):
    if path.is_file():
        ledger.append({"path": str(path), "bytes": path.stat().st_size, "sha256": digest(path)})
for phase in phases:
    for path in sorted((PROBE / phase).iterdir()):
        if path.is_file():
            ledger.append({"path": str(path), "bytes": path.stat().st_size, "sha256": digest(path)})
save("artifact-hashes.json", ledger)
manifest = {"case_id": "actors::runtime.f4.council_channel2_target_appearance", "status": "scoped target appearance contrast pending root review",
    "source_ids": ["sym_76edc63dfa412c995d5b4903"], "supporting_revision_source_ids": ["sym_e07208678159394cd9dfb299"],
    "source_trace": str(ROOT / "server/traces-f4-council-shield001/decrypted_bap.jsonl"), "trace_sha256": digest(trace),
    "connection": 1, "current": 32, "session": a["session_id"], "guardian": 821788672, "owner_hex": "78fb8004", "physical_handle_hex": "61faca68",
    "image_count": 16, "bracket_count": 32, "physical_observation_count": 64, "camera_and_player_pose_held": first_pose,
    "s05_frames": [r["original_frame"]["frame_order"] for r in authority_rows], "s05_sequences": [r["sensor_sequence"] for r in authority_rows],
    "additional_initial_framing_frames": [r["original_frame"]["frame_order"] for r in rows if r["record"]["bits"] == 3],
    "c06_frames": [r["frame_order"] for r in changes], "c06_lines": [r["line"] for r in changes],
    "representative_originals": [{k: r[k] for k in ("phase", "source_original", "bundle_original", "sha256")} for r in representatives],
    "claim": "For the source-bound Council side shield, channel2 target1→0→1 under matched newer revisions removes and restores the shimmering doorway panes; same-target revision1→2 preserves them. Physical current/target and original acknowledgments agree; channels0/1, immediate revisions, Generation, Enabled and exact ownership remain held.",
    "limits": ["Visual appearance only: no ordinary collision crossing, global channel polarity, intermediate threshold, all revision values or Immediate proof.", "F4 triplets remain distinct from accepted F22 behavior.", "Normal F15 co-publication and changing renderer artifacts are preserved. Do not attribute broad lighting or bright weapon/render regions to the target.", "The early driver completion was rejected; full-frame follow-up, original controlled images and exact native binding supply the effect witness.", "Catalog row activity was corrected from an assumed Director15 to source descriptor map4 after an exact guard refusal; both original reader and refusal remain preserved.", "Disclosed checkpoint fixture, ordinary measured travel and bounded controller input; no mission earning, completion or combat result claim."],
    "closure": closure, "artifact_ledger_sha256": digest(OUT / "artifact-hashes.json")}
save("manifest.json", manifest)
print(json.dumps({"output": str(OUT), "s05_frames": manifest["s05_frames"], "c06_frames": manifest["c06_frames"], "artifact_count": len(ledger), "ledger_sha256": manifest["artifact_ledger_sha256"]}))
