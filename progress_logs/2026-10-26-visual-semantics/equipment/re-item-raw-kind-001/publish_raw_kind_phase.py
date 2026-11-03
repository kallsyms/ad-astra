"""Publish one of three fixed phases through the reviewed private handler."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import sqlite3
import subprocess
import sys
import time

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
sys.path.insert(0, str(ROOT))
from inspect_equip_trace import children

CASE = ROOT / "evidence/cases/eq-item-raw-kind-001/trial-001"
KEY = 0x60000019D4579372
BODY_A = "4c48a2e11bbf90560bfe5b6c24ae33eabd309b3cf5f1eff1853da2aae4abcc3a"
BODY_B = "4026cc415ca6e541efc292c7aa52a8f287a42223d0ba20f17ad324e0c8df0214"


def write(path, value):
    with path.open("x") as stream:
        json.dump(value, stream, indent=2)
        stream.write("\n")
        stream.flush()
        os.fsync(stream.fileno())


def target_records():
    found = []
    for line in (CASE / "traces/decrypted_bap.jsonl").read_bytes().splitlines():
        frame = json.loads(line)
        if frame.get("direction") != "server_to_client" or frame.get("id") != 123:
            continue
        for parent, parent_key, sequence, flags, token, key, body in children(bytes.fromhex(frame["payload_hex"])):
            if token == 0x0EB6AC38 and key == KEY and body:
                found.append((frame, sequence, body))
    return found


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("phase", choices=("A", "B", "A2"))
    phase = parser.parse_args().phase
    stem = {"A": "A-reference-projection001", "B": "B", "A2": "A2"}[phase]
    previous, next_value, expected, output = {
        "A": (36366, 36366, BODY_A, BODY_A),
        "B": (36366, 36375, BODY_A, BODY_B),
        "A2": (36375, 36366, BODY_B, BODY_A),
    }[phase]
    assert not (CASE / (stem + "-request.json")).exists(), "never replay a possibly installed phase"
    if phase != "A":
        prior = "A-reference-projection001" if phase == "B" else "B"
        receipt = json.loads((CASE / (prior + "-receipt.json")).read_text())
        assert receipt["status"] == "written" and receipt["result"]["whole_runtime_item_write_completed"]
    observed = target_records()
    if phase == "A":
        refusal = json.loads((CASE / "A-receipt.json").read_text())
        assert refusal["status"] == "rejected" and refusal.get("result") is None
        assert refusal["error"] == "exact held owned selected reference kind8e0e/slot93/count1 required"
        assert len(observed) == 1, "unexpected target publication after refused first A"
    assert observed and len(observed[-1][2]) == 155
    assert hashlib.sha256(observed[-1][2]).hexdigest() == expected, "latest original target body changed or was overwritten"
    state = json.loads(subprocess.check_output(["docker", "inspect", "d1-visual-semantics-equipment-20261026-server"], text=True))[0]
    assert state["State"]["Status"] == "running"
    log = subprocess.check_output(["docker", "logs", "--since", state["State"]["StartedAt"],
                                   "d1-visual-semantics-equipment-20261026-server"], stderr=subprocess.STDOUT, text=True)
    sessions = re.findall(r'session_id=(main-[^ ]+) role=main', log)
    assert len(sessions) == 1
    session = sessions[0]
    if (CASE / "main-session.json").exists():
        assert json.loads((CASE / "main-session.json").read_text())["session_id"] == session
    else:
        write(CASE / "main-session.json", {"session_id": session})
    database = sqlite3.connect("file:" + str(CASE / "server.sqlite") + "?mode=ro", uri=True)
    database.row_factory = sqlite3.Row
    fixture = json.loads((CASE / "fixture-preparation001.json").read_text())
    item = dict(database.execute("SELECT * FROM items WHERE runtime_key_hex=?", (f"{KEY:016x}",)).fetchone())
    talents = database.execute("SELECT state_json FROM item_talent_state WHERE item_id=?", (item["id"],)).fetchone()[0]
    assert item == fixture["item"] and talents == fixture["after_talent_row"]["state_json"]
    reference = dict(database.execute("SELECT * FROM selected_item_references WHERE character_id='titan-light8' AND runtime_key_hex=?", (f"{KEY:016x}",)).fetchone())
    assert all(reference[name] == fixture["reference"][name] for name in reference if name not in ("created_at", "updated_at")), "Reference semantic inputs changed before baseline"
    reference_path = CASE / "settled-reference-projection001.json"
    if phase == "A":
        assert not reference_path.exists()
        write(reference_path, {"reference": reference, "source_reference": fixture["reference"], "limit": "Ordinary pre-A timestamp settlement only; all reference semantic values held."})
    else:
        assert reference == json.loads(reference_path.read_text())["reference"], "Measured reference changed"
    # Match the exact Store.SelectedItemReference query, not the legacy raw SQL column.
    counter = database.execute("SELECT next_item_order FROM character_inventory_state WHERE character_id='titan-light8'").fetchone()[0]
    projected_reference = dict(reference)
    projected_reference["selected_count"] = counter
    reference_sha = hashlib.sha256(json.dumps(projected_reference, separators=(",", ":")).encode()).hexdigest()
    snapshot = sqlite3.connect(CASE / (stem + "-before.sqlite"))
    database.backup(snapshot)
    snapshot.close()
    database.close()
    request = {"case_id": "eq-item-raw-kind001-" + stem, "action": "publish", "scope": "main",
               "domain": "equipment_item_raw_kind", "expected_session_id": session,
               "baseline_id": "eq-item-raw-kind001", "field": "/RawKind",
               "deadline_unix_milli": int(time.time() * 1000) + 20000,
               "parameters": {"character_id": "titan-light8", "runtime_key_hex": f"{KEY:016x}",
                              "expected_item_sha256": "ae4ea95780efc5390796d53c26c9c369c7dd2c70b8ef3eb929178a8d2d56e4b7",
                              "expected_talent_sha256": "91cee4dd39948ef48916dd91def4270879c954a97e6ed24f475d22869447bde1",
                              "expected_reference_sha256": reference_sha},
               "value": {"anchor_node": 0, "anchor_step": 0,
                         "expected_last_published_raw_kind": previous, "next_raw_kind": next_value,
                         "expected_last_published_body_sha256": expected}}
    path = CASE / (stem + "-request.json")
    write(path, request)
    data = path.read_bytes()
    digest = hashlib.sha256(data).hexdigest()
    target = ROOT / "server/visual-probe/equipment-lock-request.json"
    temporary = target.with_name("raw-kind-next-request.json")
    with temporary.open("xb") as stream:
        stream.write(data)
        stream.flush()
        os.fsync(stream.fileno())
    os.replace(temporary, target)
    (CASE / "current-request-receipt.json").write_text(json.dumps({"phase": stem, "installed_request_sha256": digest}) + "\n")
    receipt_path = ROOT / "server/visual-probe/equipment-lock-receipts.jsonl"
    deadline = time.monotonic() + 10
    while time.monotonic() < deadline:
        receipts = [json.loads(line) for line in receipt_path.read_bytes().splitlines()]
        matches = [row for row in receipts if row.get("case_id") == request["case_id"] and row.get("request_sha256") == digest]
        if matches:
            assert len(matches) == 1
            receipt = matches[0]
            write(CASE / (stem + "-receipt.json"), receipt)
            assert receipt["status"] == "written", receipt
            assert receipt["result"]["whole_runtime_item_write_completed"]
            assert receipt["result"]["after_body_sha256"] == output
            latest = target_records()[-1]
            assert hashlib.sha256(latest[2]).hexdigest() == output
            assert latest[0]["context"] == receipt["result"]["application_context"]
            assert latest[1] == receipt["result"]["resource_sequence"]
            (CASE / (stem + ".original-item.bin")).write_bytes(latest[2])
            write(CASE / (stem + "-original-frame.json"), latest[0])
            print(json.dumps({"phase": phase, "artifact_stem": stem, "frame": latest[0]["frame_order"], "body_sha256": output,
                              "context": latest[0]["context"], "whole_write_completed": True}))
            return
        time.sleep(0.2)
    raise RuntimeError("no conclusive receipt; preserve uncertainty and do not replay")


if __name__ == "__main__":
    main()
