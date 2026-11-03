"""Seal the closed, isolated own-roster stat0 comparison."""

import hashlib
import json
from pathlib import Path
import shutil
import sys


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
BASE = ROOT / "evidence/cases/eq-roster-light-stat0-001"
STAGE = ROOT / "evidence/roster-light-stage001"
sys.path.insert(0, str(STAGE))
from decode_roster_light_outputs import differences


def digest(data):
    return hashlib.sha256(data).hexdigest()


def write_json(path, value):
    with path.open("x") as stream:
        json.dump(value, stream, indent=2)
        stream.write("\n")


def main():
    phases = {}
    for label in ("A", "B", "A2"):
        case = BASE / label
        native = json.loads((case / "native-final/receipt.json").read_text())
        closed = json.loads((case / "closed-state-receipt.json").read_text())
        restore = json.loads((case / "restoration-receipt.json").read_text())
        trace = (case / "traces/decrypted_bap.jsonl").read_bytes()
        assert digest(trace) == closed["trace_sha256"]
        assert closed["matches_intended_value"] and closed["backup_rows_equal"]
        assert restore["both_owned_containers_stopped"]
        payload = bytes.fromhex(native["original_frame"]["payload_hex"])
        with (case / "native-final/original-response.payload.bin").open("xb") as stream:
            stream.write(payload)
        frames = [json.loads(line) for line in trace.splitlines()]
        generated = [row for row in frames if row.get("direction") == "client_to_server"
                     and row.get("id") == 10]
        item_actions = [row for row in generated
                        if row.get("payload_hex", "")[:4] in
                        ("0192", "0193", "0195", "0321", "0322")]
        assert not item_actions, "No native item action is part of this roster-only trial"
        phases[label] = {
            "value": native["native_value"],
            "frame_order": native["original_frame"]["frame_order"],
            "response_payload_sha256": digest(payload),
            "response_payload_bytes": len(payload),
            "records": native["records"],
            "ordinary_resource_rows": native["ordinary_resource_rows"],
            "trace_sha256": closed["trace_sha256"],
            "trace_bytes": closed["trace_bytes"],
            "ordinary_changed_tables": closed["ordinary_changed_tables"],
            "held_whole_tables": closed["held_whole_tables"],
            "no_generated_item_actions": True,
            "ordinary_generated_requests": [
                {"frame_order": row["frame_order"], "payload_hex": row["payload_hex"]}
                for row in generated],
        }
    a, b, a2 = (phases[label]["records"] for label in ("A", "B", "A2"))
    assert a == a2, "All complete resource children must restore"
    changes = differences(a, b)
    native_changes = [row for row in changes if "/native_fields/" in row["path"]]
    assert native_changes == [{
        "path": "/1/native_fields/4/value/12/value/0/0/value/1/value",
        "before": 0x80000001, "after": 0x8000002A,
    }], native_changes
    assert a[0] == b[0], "The complete non-target account resource must remain identical"
    body_a = bytes.fromhex(a[1]["body_hex"])
    body_b = bytes.fromhex(b[1]["body_hex"])
    bits = [index * 8 + bit for index, (left, right) in enumerate(zip(body_a, body_b))
            for bit in range(8) if (left ^ right) & (1 << (7 - bit))]
    assert bits == [6955, 6957, 6959, 6960], bits
    write_json(BASE / "native-comparison.json", {
        "case_id": "equipment.native.roster.stat0_value", "source_ids": [],
        "scope": "The received own P3 roster stat0 value independently changes its yellow Light labels. The P3 writer uses a local c.Light-derived scalar, not an investment.NativeStat.Value instance. No Go field mapping, generic index effect, DB Light units, combat or other consumer is inferred.",
        "native_changes": native_changes, "target_changed_bits_MSB0": bits,
        "A2_all_complete_resource_children_equal_A": True,
        "non_target_account_child_identical": True, "phases": phases,
        "visible_originals": ["A/client/007-roster.png", "B/client/010-roster.png",
                              "A2/client/008-roster.png"],
        "render_limit": "The avatar has rendering artifacts. The two numeric Light labels and held level 20 remain clearly readable; no appearance effect is claimed.",
        "normal_session_limit": "Fresh authentication, activity-session and resource-sequence rows differ. No whole DB or complete stream equality is claimed.",
        "readiness_refusal": "One B collector invocation preceded the roster response and refused before creating output or mutating state. It was retried only after ordinary content admission completed.",
    })
    source = BASE / "source"
    source.mkdir()
    for path in sorted(STAGE.iterdir()):
        if path.is_file():
            shutil.copy2(path, source / path.name)
    for name in ("prepare_roster_light_trial.py", "close_roster_light_phase.py",
                 "collect_roster_light_native.py", "seal_roster_light_trial.py"):
        shutil.copy2(ROOT / name, source / name)
    focused = ROOT / "evidence/roster-light-focused001"
    shutil.copytree(focused, BASE / "focused-checks")
    files = []
    for path in sorted(BASE.rglob("*")):
        assert not path.is_symlink(), path
        if not path.is_file() or "__pycache__" in path.parts:
            continue
        data = path.read_bytes()
        files.append({"path": str(path.relative_to(BASE)), "bytes": len(data),
                      "sha256": digest(data)})
    manifest = {"version": 1, "files": files, "count": len(files),
                "bytes": sum(row["bytes"] for row in files)}
    write_json(BASE / "manifest.json", manifest)
    print(json.dumps({"manifest_sha256": digest((BASE / "manifest.json").read_bytes()),
                      "count": manifest["count"], "bytes": manifest["bytes"],
                      "native_changes": native_changes}, indent=2))


if __name__ == "__main__":
    main()
