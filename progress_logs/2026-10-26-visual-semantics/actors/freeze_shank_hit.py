#!/usr/bin/env python3
"""Seal the stopped starter-hit control with original wire and visual data."""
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
    output = ROOT / "bundles/b6c-body-hit001"
    output.mkdir(exist_ok=False)
    source = ROOT / "server/traces-build6-body-hit001/decrypted_bap.jsonl"
    trace = output / "trace-snapshot.jsonl"
    shutil.copyfile(source, trace)
    if digest(source) != digest(trace) or not trace.read_bytes().endswith(b"\n"):
        raise RuntimeError("closed trace differs or contains an incomplete final line")
    cohort = ROOT / "probe/b6c-body-hit001"
    completed = json.loads((cohort / "completed.json").read_text())
    phases = {name: json.loads((cohort / directory / "manifest.json").read_text())
              for name, directory in (("full", completed["baseline_directory"]),
                                      ("half", "B-half"), ("after_hit", "C-after-hit"))}
    targets = {}
    for index in ("28", "29", "30", "31", "33", "34", "35", "36"):
        full, half, after = (phases[phase]["targets"][index]
                             for phase in ("full", "half", "after_hit"))
        for row in (half, after):
            for key in ("entity_owner", "bound_actor_handle", "resource_header_words"):
                if row["binding"][key] != full["binding"][key]:
                    raise RuntimeError("bound target lifetime changed")
            for key in ("pid", "starttime", "owner", "handle"):
                if row["before"][key] != full["before"][key]:
                    raise RuntimeError("damage component lifetime changed")
            for key in ("owner", "unit_handle", "definition"):
                if row["before"]["target"][key] != full["before"]["target"][key]:
                    raise RuntimeError("unit lifetime changed")
        if full["before"]["fractions"] != [1, 1, 1, 1] or half["after"]["fractions"] != [.5, 1, .5, 1]:
            raise RuntimeError("original or prepared Body fractions differ")
        current = after["before"]["fractions"]
        if current[1] != 1 or current[3] != 1 or current[0] != current[2] or not 0 < current[0] <= .5:
            raise RuntimeError("post-hit pool contract differs")
        targets[index] = {"owner": full["binding"]["entity_owner"],
            "actor_handle": full["binding"]["bound_actor_handle"],
            "damage_handle": full["before"]["handle"], "unit_handle": full["before"]["target"]["unit_handle"],
            "source_header": full["binding"]["resource_header_words"], "full": [1, 1, 1, 1],
            "raw_half": [.5, 1, .5, 1], "after_hit": current}
    inspected = subprocess.run([
        "/home/nickgregory/d1-visual-semantics-20261026/actors/bin/d1-sensor-inspect",
        "-input", str(trace), "-conn", "1", "-key", "4c63792c", "-variant", "2", "-history"],
        capture_output=True, text=True, check=True)
    decoded = json.loads(inspected.stdout)
    save(output / "decoded-c06.json", decoded)
    changes = [row for row in decoded["changes"] if str(row["record"]["sensor"]["index"]) in targets]
    grouped = {}
    for row in changes:
        grouped.setdefault(row["line"], []).append(row)
    actual_c06 = [{"line": line, "original_frame": json.loads(text), "decoded_records": grouped[line]}
                  for line, text in enumerate(trace.read_text().splitlines(), 1) if line in grouped]
    save(output / "original-c06.json", actual_c06)
    actual_s05, actual_c12 = [], []
    for connection, frame in frames(trace):
        if connection != 1:
            continue
        packet = bytes.fromhex(frame["payload_hex"])
        if len(packet) < 17:
            continue
        selected_kind = int.from_bytes(packet[9:13], "big")
        if frame["id"] == 8 and frame["direction"] == "client_to_server" and selected_kind == 0x12:
            actual_c12.append({"connection": connection, "original_frame": frame})
        if frame["id"] != 9 or frame["direction"] != "server_to_client" or selected_kind != 5:
            continue
        selected = sensor_records(packet[17:], True)
        for record in selected["records"]:
            if (record["key"] == "4c63792c" and record["variant"] == 2
                    and str(record["index"]) in targets):
                actual_s05.append({"connection": connection, "original_frame": frame,
                    "epoch": selected["epoch"], "sensor_sequence": selected["sequence"],
                    "record": record, "decoded": decode_actor_record(record),
                    "selected_response_body_hex": packet[17:].hex()})
    save(output / "original-s05.json", actual_s05)
    save(output / "original-c12.json", actual_c12)
    receipts = [json.loads(line) for line in (ROOT / "probe/receipts.jsonl").read_text().splitlines()]
    save(output / "source-fixture-receipts.json", [row for row in receipts
         if row.get("case_id", "").startswith("B6C-")])
    summary = {"case_id": "actors::runtime.f2.body_ordinary_hit_sensitivity",
        "status": "qualified_partial_observation_pending_root_review", "targets": targets,
        "pid": 165424, "guardian": 670793735, "connection": 1, "current": 152,
        "session": "activity-1d55203c-7dd0-443b-aa98-e2c782a452ae",
        "instance": "devils-lair-8812e4338e08948dbc63619cbe93fdbc",
        "source_trace": str(source), "closed_trace_sha256": digest(source),
        "control": "Eight source-bound Shanks: full Body baseline, raw half Body preconditioning, then one genuine 0.12-second L1/R1 aimed starter burst. No enemy writes after ordinary damage.",
        "ordinary_input": "Valid retained Khvostov 7G-02, native item level 1. Ammo 24 → 23. Seven retained starter items were equipped before admission; computed Light 1 and level 40 were fixed disclosed setup.",
        "visual_observation": "The Shank red bar remains full before and after raw half preconditioning, then visibly shortens to roughly one-third immediately after the ordinary hit. Original 15-fps video and four post-hit PNGs preserve the transition.",
        "causal_limit": "The same-field cohort removes unequal preconditioning among these eight members. It does not independently prove an isolated bar-to-owner mapping. Member 35 also receives damage of unisolated origin. The ordinary hit changes vitality and invokes callbacks together; the exact nameplate cache consumer and notification-only causality remain unresolved.",
        "excluded": "No absolute/max-health, shield-kind, invulnerability, death/kill, all-quantization-code or general AI claim. No enemy healing after ordinary damage.",
        "native_callback_source_review": "body-publication-source-review.json",
        "original_s05_records": len(actual_s05), "original_c06_frames": len(actual_c06),
        "original_c12_frames": len(actual_c12),
        "patch_manifest": "progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json"}
    save(output / "manifest.json", summary)
    paths = [path for path in output.iterdir() if path.is_file()]
    paths.extend(path for path in cohort.rglob("*") if path.is_file() and "video-frames" not in path.parts)
    for directory in ("aim/b6c-body-before001", "aim/b6c-body-ordinary-hit001", "fixture/body-hit001"):
        paths.extend(path for path in (ROOT / directory).rglob("*") if path.is_file())
    paths.extend(ROOT / "client" / name for name in ("b6c-ammo-before.json", "b6c-ammo-after.json",
        "b6c-player-before.json", "b6c-player-after.json", "b6c-player-limits100-001.json",
        "b6c-player-limits-restored001.json"))
    paths.extend(ROOT / "tools" / name for name in ("run_shank_body_hit.py", "freeze_shank_hit.py",
        "shank_body_cohort.py", "shank-controller-source-roster.json", "actor_visual_tape.py"))
    ledger = [{"path": str(path.relative_to(ROOT)), "bytes": path.stat().st_size, "sha256": digest(path)}
              for path in sorted(set(paths))]
    save(output / "artifact-hashes.json", ledger)
    print(json.dumps({"output": str(output), "artifacts": len(ledger),
                      "ledger_sha256": digest(output / "artifact-hashes.json"),
                      "c06_frames": len(actual_c06), "s05_records": len(actual_s05)}))


if __name__ == "__main__":
    main()
