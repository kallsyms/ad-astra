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

CASE = ROOT / "evidence/cases/eq-talent-grid-001/trial-001"
KEY = 0x60000019D457B339
BODY_A = "c1d8880577d64f5cadacf55df147fc75cb61713711573103ebb3b224b5e66abc"
BODY_B = "9b6868af160cdb96a7396229947ef7dac7578151a2cef5732cd3368d7164a218"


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
    previous, next_value, expected, output = {
        "A": (338, 338, BODY_A, BODY_A),
        "B": (338, 279, BODY_A, BODY_B),
        "A2": (279, 338, BODY_B, BODY_A),
    }[phase]
    assert not (CASE / (phase + "-request.json")).exists(), "never replay a possibly installed phase"
    if phase != "A":
        prior = "A" if phase == "B" else "B"
        receipt = json.loads((CASE / (prior + "-receipt.json")).read_text())
        assert receipt["status"] == "written" and receipt["result"]["whole_runtime_item_write_completed"]
    observed = target_records()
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
    snapshot = sqlite3.connect(CASE / (phase + "-before.sqlite"))
    database.backup(snapshot)
    snapshot.close()
    database.close()
    request = {"case_id": "eq-talent-grid001-" + phase, "action": "publish", "scope": "main",
               "domain": "equipment_talent_grid", "expected_session_id": session,
               "baseline_id": "eq-talent-grid001", "field": "/Talents/Grid",
               "deadline_unix_milli": int(time.time() * 1000) + 20000,
               "parameters": {"character_id": "titan-light8", "runtime_key_hex": f"{KEY:016x}",
                              "expected_item_sha256": "9060f8b7f9a0dcd25d1f1f9def27d1f8133409b85ade8d690af4aaeb1fe5285b",
                              "expected_talent_sha256": "525379821baf5bbc8de6973a82240feaffde929e77ea1cbf7e7f337bd4044a7c"},
               "value": {"anchor_node": 0, "anchor_step": 0,
                         "expected_last_published_grid": previous, "next_grid": next_value,
                         "expected_last_published_body_sha256": expected}}
    path = CASE / (phase + "-request.json")
    write(path, request)
    data = path.read_bytes()
    digest = hashlib.sha256(data).hexdigest()
    target = ROOT / "server/visual-probe/equipment-lock-request.json"
    temporary = target.with_name("grid-next-request.json")
    with temporary.open("xb") as stream:
        stream.write(data)
        stream.flush()
        os.fsync(stream.fileno())
    os.replace(temporary, target)
    (CASE / "current-request-receipt.json").write_text(json.dumps({"phase": phase, "installed_request_sha256": digest}) + "\n")
    receipt_path = ROOT / "server/visual-probe/equipment-lock-receipts.jsonl"
    deadline = time.monotonic() + 10
    while time.monotonic() < deadline:
        receipts = [json.loads(line) for line in receipt_path.read_bytes().splitlines()]
        matches = [row for row in receipts if row.get("case_id") == request["case_id"] and row.get("request_sha256") == digest]
        if matches:
            assert len(matches) == 1
            receipt = matches[0]
            write(CASE / (phase + "-receipt.json"), receipt)
            assert receipt["status"] == "written", receipt
            assert receipt["result"]["whole_runtime_item_write_completed"]
            assert receipt["result"]["after_body_sha256"] == output
            latest = target_records()[-1]
            assert hashlib.sha256(latest[2]).hexdigest() == output
            assert latest[0]["context"] == receipt["result"]["application_context"]
            assert latest[1] == receipt["result"]["resource_sequence"]
            (CASE / (phase + ".original-item.bin")).write_bytes(latest[2])
            write(CASE / (phase + "-original-frame.json"), latest[0])
            print(json.dumps({"phase": phase, "frame": latest[0]["frame_order"], "body_sha256": output,
                              "context": latest[0]["context"], "whole_write_completed": True}))
            return
        time.sleep(0.2)
    raise RuntimeError("no conclusive receipt; preserve uncertainty and do not replay")


if __name__ == "__main__":
    main()
