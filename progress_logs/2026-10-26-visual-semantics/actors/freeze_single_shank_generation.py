#!/usr/bin/env python3
"""Seal the stopped ordinary Restart trial against original wire and images."""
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
    output = ROOT / "bundles/b8-single-shank-generation001"
    output.mkdir(exist_ok=False)
    source = ROOT / "server/traces-build8-generation001/decrypted_bap.jsonl"
    trace = output / "trace-snapshot.jsonl"
    shutil.copyfile(source, trace)
    if digest(source) != digest(trace) or not trace.read_bytes().endswith(b"\n"):
        raise RuntimeError("closed trace changed or has an incomplete final row")
    cohort = ROOT / "probe/b8-single-shank-generation001"
    completed = json.loads((cohort / "completed.json").read_text())
    old, new = completed["before"], completed["replacement"]
    if old["bound_actor_handle"] == new["bound_actor_handle"] or old["entity_owner"] == new["entity_owner"]:
        raise RuntimeError("full actor/entity identity did not change")
    phases = []
    for name, generation, expected in (("A-generation1-visible", 1, old),
                                        ("B-generation2-transition", 2, None),
                                        ("C-generation2-replacement", 2, new)):
        samples = json.loads((cohort / name / "samples.json").read_text())
        if len(samples) != 4:
            raise RuntimeError("four coupled original samples required per phase")
        observed = []
        for sample in samples:
            if digest(ROOT / sample["screenshot"]) != sample["screenshot_sha256"]:
                raise RuntimeError("original image hash differs")
            for bracket in ("before", "after"):
                bindings = sample[bracket]["bindings"]
                for index, binding in bindings.items():
                    if index != "28" and (binding["bound"] or binding["native_generation"] != 1):
                        raise RuntimeError("peer changed during the frozen contrast")
                actor = bindings["28"]
                if actor["native_generation"] != generation:
                    raise RuntimeError("native generation differs from its phase")
                if expected is not None and (not actor["bound"]
                        or actor["bound_actor_handle"] != expected["bound_actor_handle"]
                        or actor.get("entity_owner") != expected["entity_owner"]):
                    raise RuntimeError("expected actor/entity lifetime changed")
                observed.append({"time": actor["sample_unix"], "generation": actor["native_generation"],
                                 "bound": actor["bound"], "handle": actor["bound_actor_handle"],
                                 "owner": actor.get("entity_owner"), "position": actor.get("position")})
        phases.append({"directory": str((cohort / name).relative_to(ROOT)), "samples": 4,
                       "native_brackets": observed, "samples_sha256": digest(cohort / name / "samples.json")})

    receipts = [json.loads(line) for line in (ROOT / "probe/receipts.jsonl").read_text().splitlines()]
    receipts = [row for row in receipts if row.get("case_id", "").startswith("B8-")]
    save(output / "all-case-receipts.json", receipts)
    setup = next(row for row in receipts if row["case_id"] == "B8-DISCLOSED-SETUP-001" and row["status"] == "written")
    setup_seq, epoch = setup["result"]["sensor_sequence_after"], setup["result"]["epoch"]
    all_s05 = []
    for connection, frame in frames(trace):
        if frame["id"] != 9 or frame["direction"] != "server_to_client":
            continue
        packet = bytes.fromhex(frame["payload_hex"])
        if len(packet) < 17 or int.from_bytes(packet[9:13], "big") != 5:
            continue
        selected = sensor_records(packet[17:], True)
        for record in selected["records"]:
            all_s05.append({"connection": connection, "original_frame": frame, "epoch": selected["epoch"],
                            "sensor_sequence": selected["sequence"], "record": record,
                            "selected_response_body_hex": packet[17:].hex()})
    connections = {row["connection"] for row in all_s05 if row["sensor_sequence"] == setup_seq
                   and row["epoch"] == epoch and row["record"]["key"] == "4c63792c"
                   and row["record"]["variant"] == 2 and row["record"]["index"] == 28}
    if len(connections) != 1:
        raise RuntimeError("source setup did not identify one actual native connection")
    connection = connections.pop()
    all_s05 = [row for row in all_s05 if row["connection"] == connection]
    actual_s05 = []
    for row in all_s05:
        record = row["record"]
        if record["key"] != "4c63792c":
            continue
        if record["variant"] == 2 and record["index"] in ACTORS:
            row["decoded_actor"] = decode_actor_record(record)
            actual_s05.append(row)
        elif record["variant"] == 1 and record["index"] in PARENTS:
            actual_s05.append(row)
    save(output / "all-original-s05.json", all_s05)
    save(output / "original-s05.json", actual_s05)
    setup_rows = [row for row in actual_s05 if row["sensor_sequence"] == setup_seq and row["epoch"] == epoch]
    if len(setup_rows) != 10:
        raise RuntimeError("ten authored setup records required")
    for row in setup_rows:
        if row["record"]["variant"] == 2:
            decoded = row["decoded_actor"]
            if (decoded["authority_reset"] or decoded["sensed_present"]
                    or decoded["authority"] != {"generation": 1, "unknown_04": 0,
                                                 "unknown_05": 0, "enabled": False}):
                raise RuntimeError("source setup has unexpected actor authority/framing")
    joined = [{"case_id": setup["case_id"], "receipt": setup, "original_records": setup_rows}]
    expected_sequences = set()
    for case, generation, bits in (("B8-QUALIFY-WARM-ACTOR-001", None, 14),
                                    ("B8-ORDINARY-RESTART-001", 2, 45)):
        receipt = next(row for row in receipts if row["case_id"] == case and row["status"] == "written")
        result = receipt["result"]
        matches = [row for row in actual_s05 if row["sensor_sequence"] == result["sensor_sequence_after"]
                   and row["epoch"] == result["epoch"] and row["record"]["variant"] == 2
                   and row["record"]["index"] == 28]
        if len(matches) != 1:
            raise RuntimeError("one actual control record required")
        original = matches[0]
        expected = {"unknown_04": 0, "unknown_05": 0, "enabled": True}
        if generation is not None:
            expected["generation"] = generation
        decoded = original["decoded_actor"]
        if (original["record"]["bits"] != bits or decoded["authority_reset"]
                or decoded["sensed_present"] or decoded["authority"] != expected):
            raise RuntimeError("actual restart framing or authority has an unplanned covariate")
        expected_sequences.add(original["sensor_sequence"])
        joined.append({"case_id": case, "receipt": receipt, "original_records": matches,
                       "retained_reencode_is_not_actual_wire": True})
    unexpected = [row for row in actual_s05 if row["sensor_sequence"] > setup_seq
                  and (row["sensor_sequence"] not in expected_sequences
                       or row["record"]["variant"] != 2 or row["record"]["index"] != 28)]
    save(output / "incidental-parent-peer-publications.json", unexpected)
    save(output / "joined-publications.json", joined)

    snapshots, baseline = [], None
    for case in ("B8-AUTHORITY-BEFORE-001", "B8-AUTHORITY-AFTER-001"):
        receipt = next(row for row in receipts if row["case_id"] == case and row["status"] == "observed")
        states = receipt["result"]["states"]
        subset = {f"4c63792c:1:{i}": states[f"4c63792c:1:{i}"] for i in PARENTS}
        subset.update({f"4c63792c:2:{i}": states[f"4c63792c:2:{i}"] for i in ACTORS})
        normalized = json.loads(json.dumps(subset))
        normalized["4c63792c:2:28"]["Generation"] = 1
        if baseline is None:
            baseline = normalized
        if normalized != baseline:
            raise RuntimeError("a parent/peer/unrelated target authority field changed")
        snapshots.append({"case_id": case, "actual_source_states": subset,
                          "only_selected_generation_differs_from_baseline": True})
    save(output / "authority-isolation.json", snapshots)
    report = json.loads(subprocess.run([
        "/home/nickgregory/d1-visual-semantics-20261026/actors/bin/d1-sensor-inspect",
        "-input", str(trace), "-conn", str(connection), "-key", "4c63792c", "-variant", "2", "-history"],
        capture_output=True, text=True, check=True).stdout)
    save(output / "decoded-c06.json", report)
    grouped, generations = {}, {}
    for row in report["changes"]:
        if row["record"]["sensor"]["index"] not in ACTORS:
            continue
        grouped.setdefault(row["line"], []).append(row)
        if "0" in row["record"]["native_fields"]:
            generations[str(row["record"]["sensor"]["index"])] = row["record"]["native_fields"]["0"]
    wanted = {str(i): 2 if i == 28 else 1 for i in ACTORS}
    if generations != wanted:
        raise RuntimeError("original C06 did not acknowledge the expected actor generations")
    original_c06 = [{"line": line, "original_frame": json.loads(text), "decoded_records": grouped[line]}
                    for line, text in enumerate(trace.read_text().splitlines(), 1) if line in grouped]
    save(output / "original-c06.json", original_c06)
    summary = {"status": "scoped_ordinary_restart_replacement_pending_root_review",
               "case_id": "actors::runtime.f2.generation_ordinary_restart_replacement",
               "source_trace": str(source), "closed_trace_sha256": digest(source), "phases": phases,
               "pid": 187559, "guardian": 586907649, "current": 152, "connection": connection,
               "session": completed["session"], "old_handle": old["bound_actor_handle"],
               "new_handle": new["bound_actor_handle"], "old_owner": old["entity_owner"], "new_owner": new["entity_owner"],
               "received_generations": generations, "incidental_parent_peer_publications": len(unexpected),
               "scope": "Ordinary server Restart publishes actor Generation 1 to 2 with Enabled held true. Original authority has reset=false, no sensed body, no route/command/passenger changes, and unchanged companion enums. Native source28 binds a new full actor/entity identity; same-view originals show the old Shank, an empty view while the new allocation approaches, and a rendered replacement.",
               "limits": "One source-authored fixed-Shank context only. No death, universal visibility flag, all generation values, F1 quota, carrier generation or earned completion claim. Source controller population is not total world actor count. Lighting/capture rectangles remain in all originals and do not acquire a Generation meaning.",
               "restoration": "65/85 player limits restored; owned RPCS3/server stopped; original DB and launcher restored. No lower-generation or expired-actor write was used as reversion.",
               "patch_manifest": "progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json"}
    save(output / "manifest.json", summary)
    paths = [path for path in output.iterdir() if path.is_file()]
    for directory in (cohort, ROOT / "aim/b8-single-shank-generation001", ROOT / "fixture/actor-generation001", ROOT / "source/private-build8"):
        paths.extend(path for path in directory.rglob("*") if path.is_file())
    paths.extend(ROOT / "tools" / name for name in ("read_shank_generations.py", "shank_generation_tape.py",
                 "run_single_shank_generation.py", "freeze_single_shank_generation.py", "shank-controller-source-roster.json"))
    paths.extend(ROOT / "client" / name for name in ("b8-player-before002.json", "b8-runtime-preflight.json",
                 "b8-player-limits100-001.json", "b8-player-limits-restored001.json", "b8-world-gate002.png",
                 "b8-native-preflight-after001.png", "b8-lair-card001.png", "b8-refinery-console001.png"))
    ledger = [{"path": str(path.relative_to(ROOT)), "bytes": path.stat().st_size, "sha256": digest(path)} for path in sorted(set(paths))]
    save(output / "artifact-hashes.json", ledger)
    print(json.dumps({"output": str(output), "artifacts": len(ledger), "ledger_sha256": digest(output / "artifact-hashes.json"),
                      "actual_connection": connection, "incidental_publications": len(unexpected), "original_c06_frames": len(original_c06)}))


if __name__ == "__main__":
    main()
