#!/usr/bin/env python3
"""Select numeric closed XP evidence remotely; keep name-bearing traces private."""

import hashlib
import json
from pathlib import Path
import sys


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation/combat-xp1417")
RAM = Path("/run/user/1000/d1-combat-xp1417-233")
EVIDENCE = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/presentation/combat-xp1417/evidence")
sys.path.insert(0, str(RAM / "B/tools"))
from analyze_bap7b_capture import parse_bap7b_payload


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def pin(path):
    raw = path.read_bytes()
    return {"path": str(path), "bytes": len(raw), "sha256": sha(raw)}


def location(row):
    return {key: row[key] for key in ("frame_order", "frame_ts", "conn_index", "id", "context")}


def select(leg, before_name, after_name, payload_sha):
    before_path = RAM / leg / "snapshots" / before_name / "policy-state1414.private.json"
    after_path = RAM / leg / "snapshots" / after_name / "policy-state1414.private.json"
    before, after = (json.loads(path.read_text()) for path in (before_path, after_path))
    events = [json.loads(row["event_json"]) for row in after["events"] if row not in before["events"]]
    combat = [event for event in events if event["type"] == "combat.report"]
    kills = [event for event in combat if event["data"]["kind"] == "kill"]
    assert len(kills) == 1 and kills[0]["data"]["xp"] == 15
    assert kills[0]["data"]["quest_combat_fact"]["payload_sha256"] == payload_sha
    trace = EVIDENCE / leg / "server/traces/decrypted_bap.jsonl"
    records, requests = [], []
    for line in trace.read_text().splitlines():
        row = json.loads(line)
        if "payload_hex" not in row:
            continue
        raw = bytes.fromhex(row["payload_hex"])
        if row["id"] == 8 and row["direction"] == "client_to_server" and sha(raw[21:]) == payload_sha:
            assert int.from_bytes(raw[9:13], "big") == 0x12
            assert int.from_bytes(raw[13:17], "big") == len(raw) - 21
            assert raw[17:21] == bytes(4)
            requests.append({**location(row), "whole_request_sha256": sha(raw),
                             "whole_request_bytes": len(raw), "body_hex": raw[21:].hex()})
        if row["id"] != 0x7b or row["direction"] != "server_to_client":
            continue
        for parent in parse_bap7b_payload(row, raw):
            for ordinal, child in enumerate(parent.children):
                if child.key != 0x200000000ef35ec8 or child.token not in (0xeb4b8439, 0x30d274d2):
                    continue
                records.append({**location(row), "whole_parent_sha256": sha(raw),
                                "whole_parent_bytes": len(raw), "parent_type": parent.parent_type,
                                "parent_key": f"{parent.parent_key:016x}", "child_ordinal": ordinal,
                                "token": f"{child.token:08x}", "key": f"{child.key:016x}",
                                "body_hex": child.payload.hex(), "sha256": sha(child.payload)})
    assert len(requests) == 1
    levels = [before["character"]["level"], after["character"]["level"]]
    counters = [{"phase": phase, "rows": [{"slot": row["slot"],
                  "values": [row["value0"], row["value1"], row["value2"]]}
                  for row in value["reward_progressions"]]}
                for phase, value in (("before", before), ("after", after))]
    awards = [row for row in after["awards"] if row not in before["awards"]]
    return {"leg": leg, "policy": before["policy"], "levels": levels, "counters": counters,
            "combat": combat, "new_awards": awards, "kill_request": requests[0],
            "selected_world_records": records, "pins": [pin(trace), pin(before_path), pin(after_path)],
            "privacy": "Only numeric selected/world child bodies and the exact C12 body exported; whole trace retained remotely."}, before


def main():
    a, baseline_a = select("A", "baseline1447", "after1490",
                           "5c0fd4c1d166c04ee20ec013aa4bbeb18a5a3a1bbc7986881133ab498cf9fa3a")
    b, baseline_b = select("B", "baseline1516", "after1555",
                           "e0e76d84d3a807ffc1b5e016bf738b5b632457862c3b5743b7c9a49f490b5e22")
    del baseline_a["policy"], baseline_b["policy"]
    assert baseline_a == baseline_b
    result = {"id": "P40-closed-selection1566", "baseline_equal_except_policy_label": True,
              "legs": [a, b], "selector": pin(Path(__file__))}
    destination = EVIDENCE / "closed-selected1566.json"
    assert not destination.exists()
    destination.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(pin(destination)))


if __name__ == "__main__":
    main()
