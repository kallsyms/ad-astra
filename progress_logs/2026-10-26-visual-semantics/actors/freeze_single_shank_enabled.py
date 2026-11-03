#!/usr/bin/env python3
"""Seal the stopped Enabled contrast using actual sparse publications."""
import hashlib
import json
from pathlib import Path
import shutil
import subprocess
import sys

ROOT = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001")
sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/source/tools")
from analyze_story_sensors import frames, sensor_records
from offline_actor_record import decode_actor_record

ACTORS = (28, 29, 30, 31, 33, 34, 35, 36)
PARENTS = (27, 32)


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def save(path, value):
    with path.open("x") as stream:
        json.dump(value, stream, indent=2)
        stream.write("\n")


def main():
    output = ROOT / "bundles/b7-single-shank-enabled001"
    output.mkdir(exist_ok=False)
    source = ROOT / "server/traces-build7-single-shank001/decrypted_bap.jsonl"
    trace = output / "trace-snapshot.jsonl"
    shutil.copyfile(source, trace)
    if digest(source) != digest(trace) or not trace.read_bytes().endswith(b"\n"):
        raise RuntimeError("closed trace differs or contains an incomplete final line")
    cohort = ROOT / "probe/b7-single-shank-enabled001"
    completed = json.loads((cohort / "completed.json").read_text())
    owner = completed["cold_enabled_owner"]
    phases = []
    for name, expected in (("A-disabled", 0), ("B-one-enabled", 1),
                           ("C-warm-disabled", 1), ("D-warm-restored", 1)):
        samples = json.loads((cohort / name / "samples.json").read_text())
        if len(samples) != 4:
            raise RuntimeError("four coupled original samples required per phase")
        handles = set()
        for sample in samples:
            if digest(ROOT / sample["screenshot"]) != sample["screenshot_sha256"]:
                raise RuntimeError("original image hash differs")
            for bracket in ("before", "after"):
                bindings = sample[bracket]["bindings"]
                bound = {key: value for key, value in bindings.items() if value["bound"]}
                if len(bound) != expected or (bound and set(bound) != {"28"}):
                    raise RuntimeError("unexpected native allocation in a frozen bracket")
                if bound:
                    selected = bound["28"]
                    if selected["entity_owner"] != owner:
                        raise RuntimeError("warm owner changed")
                    handles.add(selected["bound_actor_handle"])
        phases.append({"directory": str((cohort / name).relative_to(ROOT)), "samples": 4,
            "expected_native_bound_count": expected, "observed_actor_handles": sorted(handles),
            "owner": owner if expected else None, "samples_sha256": digest(cohort / name / "samples.json")})

    receipts = [json.loads(line) for line in (ROOT / "probe/receipts.jsonl").read_text().splitlines()]
    selected_receipts = [row for row in receipts if row.get("case_id", "").startswith("B7-")]
    save(output / "all-case-receipts.json", selected_receipts)
    actual_s05, all_s05 = [], []
    for connection, frame in frames(trace):
        if connection != 1 or frame["id"] != 9 or frame["direction"] != "server_to_client":
            continue
        packet = bytes.fromhex(frame["payload_hex"])
        if len(packet) < 17 or int.from_bytes(packet[9:13], "big") != 5:
            continue
        selected = sensor_records(packet[17:], True)
        for record in selected["records"]:
            row = {"connection": connection, "original_frame": frame, "epoch": selected["epoch"],
                   "sensor_sequence": selected["sequence"], "record": record,
                   "selected_response_body_hex": packet[17:].hex()}
            all_s05.append(row)
            if record["key"] != "4c63792c":
                continue
            if record["variant"] == 2 and record["index"] in ACTORS:
                row["decoded_actor"] = decode_actor_record(record)
                actual_s05.append(row)
            elif record["variant"] == 1 and record["index"] in PARENTS:
                actual_s05.append(row)
    save(output / "original-s05.json", actual_s05)
    save(output / "all-original-s05.json", all_s05)
    setup = next(row for row in selected_receipts if row["case_id"] == "B7-DISABLED-SETUP-001"
                 and row["status"] == "written")
    setup_seq = setup["result"]["sensor_sequence_after"]
    setup_rows = [row for row in actual_s05 if row["sensor_sequence"] == setup_seq
                  and row["epoch"] == setup["result"]["epoch"]]
    if len(setup_rows) != 10:
        raise RuntimeError("ten original source setup records required")
    for row in setup_rows:
        if row["record"]["variant"] == 2:
            decoded = row["decoded_actor"]
            if (decoded["authority_reset"] or decoded["sensed_present"]
                    or decoded["authority"] != {"generation": 1, "unknown_04": 0, "unknown_05": 0, "enabled": False}):
                raise RuntimeError("initial disabled/generation-1 source authority differs")
    joined = [{"case_id": setup["case_id"], "receipt": setup, "original_records": setup_rows}]
    expected_cases = (("B7-SHANK28-COLD-ENABLE-001", True),
                      ("B7-SHANK28-WARM-DISABLE-001", False),
                      ("B7-SHANK28-WARM-RESTORE-001", True),
                      ("B7-SHANK28-FIXTURE-RESTORE-001", False))
    expected_sequences = set()
    for case, enabled in expected_cases:
        receipt = next(row for row in selected_receipts if row["case_id"] == case and row["status"] == "written")
        result = receipt["result"]
        matches = [row for row in actual_s05 if row["sensor_sequence"] == result["sensor_sequence_after"]
                   and row["epoch"] == result["epoch"] and row["record"]["variant"] == 2
                   and row["record"]["index"] == 28]
        if len(matches) != 1:
            raise RuntimeError("one original sparse actor update required")
        original = matches[0]
        decoded = original["decoded_actor"]
        if (original["record"]["bits"] != 14 or decoded["authority_reset"] or decoded["sensed_present"]
                or decoded["authority"] != {"unknown_04": 0, "unknown_05": 0, "enabled": enabled}):
            raise RuntimeError("actual update changes a companion actor field")
        expected_sequences.add(original["sensor_sequence"])
        joined.append({"case_id": case, "receipt": receipt, "original_records": matches,
            "retained_reencode_is_not_actual_wire": True,
            "retained_generation": 1, "actual_generation_omitted": True})
    after_setup = [row for row in actual_s05 if row["sensor_sequence"] > setup_seq]
    unexpected = [row for row in after_setup if row["sensor_sequence"] not in expected_sequences
                  or row["record"]["variant"] != 2 or row["record"]["index"] != 28]
    save(output / "incidental-parent-peer-publications.json", unexpected)
    save(output / "joined-publications.json", joined)

    # Compare the actual retained source parents/peers across independent
    # read-only authority snapshots, while preserving all unrelated states.
    snapshots = []
    baseline = None
    for case in ("B7-AUTHORITY-DISABLED-001", "B7-AUTHORITY-ONE-ENABLED-001",
                 "B7-AUTHORITY-WARM-DISABLED-001", "B7-AUTHORITY-WARM-RESTORED-001"):
        receipt = next(row for row in selected_receipts if row["case_id"] == case and row["status"] == "observed")
        states = receipt["result"]["states"]
        subset = {f"4c63792c:1:{index}": states[f"4c63792c:1:{index}"] for index in PARENTS}
        subset.update({f"4c63792c:2:{index}": states[f"4c63792c:2:{index}"] for index in ACTORS})
        normalized = json.loads(json.dumps(subset))
        normalized["4c63792c:2:28"]["Enabled"] = False
        if baseline is None:
            baseline = normalized
        if normalized != baseline:
            raise RuntimeError("retained source parent/peer or unrelated selected field changed")
        snapshots.append({"case_id": case, "actual_source_states": subset,
                          "only_selected_enabled_differs_from_baseline": True})
    save(output / "authority-isolation.json", snapshots)
    report = json.loads(subprocess.run([
        "/home/nickgregory/d1-visual-semantics-20261026/actors/bin/d1-sensor-inspect",
        "-input", str(trace), "-conn", "1", "-key", "4c63792c", "-variant", "2", "-history"],
        capture_output=True, text=True, check=True).stdout)
    save(output / "decoded-c06.json", report)
    changes = [row for row in report["changes"] if row["record"]["sensor"]["index"] in ACTORS]
    grouped = {}
    generations = {}
    for row in changes:
        grouped.setdefault(row["line"], []).append(row)
        fields = row["record"]["native_fields"]
        if "0" in fields:
            generations[str(row["record"]["sensor"]["index"])] = fields["0"]
    if set(generations) != {str(index) for index in ACTORS} or set(generations.values()) != {1}:
        raise RuntimeError("received actor generations differ")
    original_c06 = [{"line": line, "original_frame": json.loads(text), "decoded_records": grouped[line]}
                    for line, text in enumerate(trace.read_text().splitlines(), 1) if line in grouped]
    save(output / "original-c06.json", original_c06)
    summary = {"status": "qualified_scoped_allocation_and_warm_retention_pending_root_review",
        "case_ids": ["actors::runtime.f2.enabled_cold_allocation", "actors::runtime.f2.enabled_warm_retention_visible"],
        "source_trace": str(source), "closed_trace_sha256": digest(source), "phases": phases,
        "pid": 175430, "guardian": 133922816, "current": 152, "connection": 1,
        "session": "activity-f8ea8fcd-50ad-4924-b59b-2e564b6f8e58", "owner": owner,
        "received_generations": generations, "actual_control_publications": 4,
        "initial_source_setup_records": 10, "incidental_parent_peer_publications": len(unexpected),
        "scope": "Eight disabled generation-1 controllers were unbound. Enabling source28 allocated one exact actor; the rendered lone Shank approached and fired. Same-generation false and true retained that actor and visible attacks, with seven peers unbound.",
        "camera_limit": "The observer was aimed after cold allocation, so cold allocation is qualified as an indirect mechanism with rendered output, not a pure same-camera visibility toggle. Warm false/true uses the same observer view.",
        "visual_artifacts": "Some originals contain rectangular bright regions (observed A01, B00, D03). Clean observed representatives A00/A03, B01/B03, C00/C01/C03, D00/D01 show the scoped result. Every original remains retained and hashed.",
        "limits": "Fixed-Shank route at generation1 only. No general despawn, visibility/AI enable, death, new-generation or command/route semantics are inferred. Allocation count is separate from direct on-screen count.",
        "restoration": "The final actual sparse update restores source28 Enabled=false. Warm native binding can remain; the player65/85 limits were restored and both processes stopped. The original DB and launcher are restored.",
        "patch_manifest": "progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json"}
    save(output / "manifest.json", summary)
    paths = [path for path in output.iterdir() if path.is_file()]
    paths.extend(path for path in cohort.rglob("*") if path.is_file())
    for directory in ("aim/b7-single-shank001", "fixture/single-shank-enabled001", "probe/private-build007"):
        paths.extend(path for path in (ROOT / directory).rglob("*") if path.is_file())
    paths.extend(ROOT / "tools" / name for name in ("read_shank_bindings.py", "shank_binding_tape.py",
        "run_single_shank_enabled.py", "freeze_single_shank_enabled.py", "shank-controller-source-roster.json"))
    paths.extend(ROOT / "client" / name for name in ("b7-ammo-before.json", "b7-ammo-after.json",
        "b7-player-before.json", "b7-player-after.json", "b7-context001.json",
        "b7-player-limits100-001.json", "b7-player-limits-restored001.json"))
    ledger = [{"path": str(path.relative_to(ROOT)), "bytes": path.stat().st_size, "sha256": digest(path)}
              for path in sorted(set(paths))]
    save(output / "artifact-hashes.json", ledger)
    print(json.dumps({"output": str(output), "artifacts": len(ledger), "ledger_sha256": digest(output / "artifact-hashes.json"),
        "incidental_parent_peer_publications": len(unexpected), "original_c06_frames": len(original_c06)}))


if __name__ == "__main__":
    main()
