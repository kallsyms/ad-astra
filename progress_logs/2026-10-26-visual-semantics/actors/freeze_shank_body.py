#!/usr/bin/env python3
"""Seal the stopped cohort trial, preserving original wire and image witnesses."""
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


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def save(path, value):
    with path.open("x") as stream:
        json.dump(value, stream, indent=2)
        stream.write("\n")


def main():
    output = ROOT / "bundles/b6b-body-cohort001"
    output.mkdir(exist_ok=False)
    source = ROOT / "server/traces-build6-refinery-shanks001/decrypted_bap.jsonl"
    trace = output / "trace-snapshot.jsonl"
    shutil.copyfile(source, trace)
    if digest(source) != digest(trace) or not trace.read_bytes().endswith(b"\n"):
        raise RuntimeError("closed original trace differs or has an incomplete final row")
    cohort = ROOT / "probe/b6b-body-window002"
    manifests = {name: json.loads((cohort / directory / "manifest.json").read_text())
                 for name, directory in (("full", "original"), ("half", "B-half003"),
                                         ("restored", "A-restored"))}
    owners = {}
    for index in ("28", "29", "30", "31", "33", "34", "35", "36"):
        before, half, restored = (manifests[phase]["targets"][index]
                                  for phase in ("full", "half", "restored"))
        binding = before["binding"]
        for row in (half, restored):
            for field in ("entity_owner", "bound_actor_handle", "resource_header_words"):
                if binding[field] != row["binding"][field]:
                    raise RuntimeError("cohort identity changed")
        if (before["after"]["fractions"] != [1, 1, 1, 1]
                or half["after"]["fractions"] != [.5, 1, .5, 1]
                or restored["after"]["fractions"] != [1, 1, 1, 1]):
            raise RuntimeError("cohort treatment or restoration differs")
        owners[index] = {"owner": binding["entity_owner"],
                         "actor_handle": binding["bound_actor_handle"],
                         "damage_handle": before["before"]["handle"],
                         "unit_handle": before["before"]["target"]["unit_handle"]}
    inspected = subprocess.run([
        "/home/nickgregory/d1-visual-semantics-20261026/actors/bin/d1-sensor-inspect",
        "-input", str(trace), "-conn", "3", "-key", "4c63792c", "-variant", "2", "-history"],
        capture_output=True, text=True, check=True)
    decoded = json.loads(inspected.stdout)
    save(output / "decoded-c06.json", decoded)
    changes = [row for row in decoded["changes"] if str(row["record"]["sensor"]["index"]) in owners]
    grouped = {}
    for row in changes:
        grouped.setdefault(row["line"], []).append(row)
    actual_c06 = []
    for line, text in enumerate(trace.read_text().splitlines(), 1):
        if line in grouped:
            actual_c06.append({"line": line, "original_frame": json.loads(text),
                               "decoded_records": grouped[line]})
    save(output / "original-c06.json", actual_c06)
    actual_s05 = []
    for connection, frame in frames(trace):
        if connection != 3 or frame["id"] != 9 or frame["direction"] != "server_to_client":
            continue
        packet = bytes.fromhex(frame["payload_hex"])
        if len(packet) < 17 or int.from_bytes(packet[9:13], "big") != 5:
            continue
        selected = sensor_records(packet[17:], True)
        for record in selected["records"]:
            if (record["key"] == "4c63792c" and record["variant"] == 2
                    and str(record["index"]) in owners):
                actual_s05.append({"connection": connection, "original_frame": frame,
                    "epoch": selected["epoch"], "sensor_sequence": selected["sequence"],
                    "record": record, "decoded": decode_actor_record(record),
                    "selected_response_body_hex": packet[17:].hex()})
    save(output / "original-s05.json", actual_s05)
    receipts = [json.loads(line) for line in (ROOT / "probe/receipts.jsonl").read_text().splitlines()]
    save(output / "source-fixture-receipts.json", [row for row in receipts
         if row.get("case_id", "").startswith("B6B-")])
    paths = [trace, output / "decoded-c06.json", output / "original-c06.json",
             output / "original-s05.json", output / "source-fixture-receipts.json"]
    for directory in (cohort, ROOT / "probe/b6b-body-window001"):
        paths.extend(path for path in directory.rglob("*") if path.is_file())
    for name in ("b6b-player-limits100-001.json", "b6b-player-limits-restored001.json"):
        paths.append(ROOT / "client" / name)
    paths.extend(path for path in (ROOT / "source-tags/b6-shank").iterdir() if path.is_file())
    paths.extend(ROOT / "tools" / name for name in (
        "shank_body_cohort.py", "shank-controller-source-roster.json", "actor_visual_tape.py",
        "read_refinery_shank.py", "fixed_actor_snapshot.py", "run_shank_body_window.py",
        "run_shank_body_settled_window.py", "run_shank_body_treatment.py", "freeze_shank_body.py"))
    ledger = [{"path": str(path.relative_to(ROOT)), "bytes": path.stat().st_size,
               "sha256": digest(path)} for path in sorted(set(paths))]
    save(output / "artifact-hashes.json", ledger)
    manifest = {"case_id": "actors::runtime.f2.body_cohort_half_unresolved",
        "status": "inconclusive_visual_claim_not_promoted",
        "source_trace": str(source), "closed_trace_sha256": digest(source),
        "artifact_ledger_sha256": digest(output / "artifact-hashes.json"),
        "cohort": owners, "pid": 131231, "guardian": 1023115274, "connection": 3,
        "session": "activity-3f563ee1-7b4f-4d9a-93a3-198e87f75ddd", "current": 152,
        "control": "Eight source-authored Shanks: Body copies 1 → 0.5 → 1; second kind-3 pool fixed at 1.",
        "visual_result": "The centered Shank nameplate remains a full red bar in all three tapes. Individual bar identity is not claimed; all eight bound same-archetype actors received the same treatment.",
        "limit": "Direct memory treatment may bypass a native cached UI or damage-change notification. C06 values alone do not prove visible health-bar meaning or durability. No shield-kind pool exists in this source contract.",
        "prewrite_failures": ["An initial read-only capture preceded complete allocation; no Body write occurred.",
            "Numeric JSON guard keys differed after manifest serialization; no Body write occurred. The comparison was corrected without changing native offset guards."],
        "restoration": "All eight exact owners restored to original Body values. Current-life player assist restored to 65/85 limits. Owned RPCS3 and server stopped; launcher restored to original DB and build4.",
        "original_s05_records": len(actual_s05), "original_c06_frames": len(actual_c06),
        "tapes": ["probe/b6b-body-window002/" + phase for phase in (
            "A-full", "B-half-tape", "A-restored-tape")],
        "patch_manifest": "progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json"}
    save(output / "manifest.json", manifest)
    print(json.dumps({"output": str(output), "artifacts": len(ledger),
                      "c06_frames": len(actual_c06), "s05_records": len(actual_s05)}))


if __name__ == "__main__":
    main()
