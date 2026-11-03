#!/usr/bin/env python3
"""Qualify actual paired self/selected/own-page joins without exporting names."""

import argparse
import hashlib
import json
from pathlib import Path
import sqlite3
import sys
import time
import yaml


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/identity/paired-public-inspect436c")
TRACE = ROOT / "evidence/server/traces-inspect436"
sys.path.insert(0, "/home/nickgregory/d1-visual-semantics-20261026/actors/crota-cursor001/tools")
from analyze_bap7b_capture import parse_bap7b_payload


def metadata(row):
    return {key: row[key] for key in ("conn_index", "frame_order", "context", "frame_ts")}


def qualify(role, output):
    address, parent_key, character_key = {
        "subject": ("172.31.180.20", 0x400000001abad13f, 0x2000000021f35ec8),
        "observer": ("172.31.180.21", 0x400000002abad13f, 0x2000000031f35ec8),
    }[role]
    online_name = yaml.safe_load((ROOT / role / "client/rpcs3/rpcn.yml").read_text())["NPID"]
    bindings = json.loads((ROOT / "server/bindings.json").read_text())
    with sqlite3.connect("file:" + str(ROOT / "server/working.sqlite") + "?mode=ro", uri=True) as db:
        row = db.execute("SELECT id,display_name,parent_key_hex,selected_character_id FROM accounts "
                         "WHERE lower(parent_key_hex)=?", (f"{parent_key:016x}",)).fetchone()
        assert row and bindings[address] == row[0], "explicit IP/account binding mismatch"
        assert row[1] == online_name and int(row[2], 16) == parent_key, "profile/DB self identity mismatch"
        selected = db.execute("SELECT runtime_key_hex FROM characters WHERE id=?", (row[3],)).fetchone()[0]
        assert int(selected, 16) == character_key, "selected DB key mismatch"
    connections = []
    for path in TRACE.glob("connection-*.bap.jsonl"):
        raw = path.read_bytes()
        complete = raw[:raw.rfind(b"\n") + 1]
        rows = [json.loads(line) for line in complete.splitlines()]
        if not rows:
            continue
        header = rows[0]
        if header.get("client", "").rsplit(":", 1)[0] == address and header.get("server") == "172.31.180.10:10000":
            connections.append((int(path.name.split("-")[1].split(".")[0]), rows, complete, path))
    assert connections, "latest main connection not present yet"
    index, rows, complete, source = max(connections, key=lambda value: value[0])
    queries, selections, subscriptions, own_pages = [], [], {}, {}
    for row in rows:
        body = bytes.fromhex(row.get("payload_hex", ""))
        if row.get("direction") == "client_to_server" and row.get("id") == 0x17:
            if len(body) == 40 and int.from_bytes(body[:2], "big") == 1 and body[4:20].rstrip(b"\0").decode() == online_name:
                answers = [candidate for candidate in rows if candidate.get("id") == 0x18 and
                           candidate.get("direction") == "server_to_client" and
                           candidate.get("context") == row["context"]]
                assert len(answers) == 1, "actual self answer not uniquely present in complete prefix"
                answer = answers[0]
                answer_body = bytes.fromhex(answer["payload_hex"])
                assert len(answer_body) == 50 and answer_body[:2] == b"\x00\xc8", "self answer status/length"
                assert answer_body[2:42] == body and int.from_bytes(answer_body[42:], "big") == parent_key, "self answer identity/key"
                queries.append({"query": metadata(row), "answer": metadata(answer),
                                "actual_name_equals_profile_and_DB": True,
                                "returned_account_key": f"{parent_key:016x}"})
        if row.get("direction") == "client_to_server" and row.get("id") == 0x0a and body[:2] == b"\x01\xf8":
            assert len(body) == 11 and body[10] == 0, "selected request layout"
            assert int.from_bytes(body[2:10], "big") == character_key, "actual selected key"
            selections.append(metadata(row))
        if row.get("direction") == "client_to_server" and row.get("id") == 0x0c and len(body) == 9:
            if body[0] in (0, 2) and int.from_bytes(body[1:], "big") == parent_key:
                subscriptions[body[0]] = metadata(row)
        if row.get("direction") == "server_to_client" and row.get("id") == 0x7b:
            for parent in parse_bap7b_payload(row, body):
                if parent.parent_type in (0, 2) and parent.parent_key == parent_key and parent.flags & 1:
                    assert any(child.key == character_key for child in parent.children), "full own page selected membership"
                    own_pages[parent.parent_type] = metadata(row)
    assert queries and selections and set(subscriptions) == {0, 2} and set(own_pages) == {0, 2}, "ordinary selected/self/own-page milestones not complete"
    prefix = output.parent / f"{role}-main{index:03d}-complete.private.jsonl"
    assert not prefix.exists()
    prefix.write_bytes(complete)
    return {"role": role, "connection_index": index, "account_key": f"{parent_key:016x}",
            "character_key": f"{character_key:016x}", "explicit_IP_account_binding_equal_DB": True,
            "actual_self_lookup": queries, "selected_character_requests": selections,
            "actual_own_subscriptions": subscriptions, "actual_full_own_pages": own_pages,
            "prefix": {"source": str(source), "private_copy": str(prefix), "bytes": len(complete),
                       "sha256": hashlib.sha256(complete).hexdigest()},
            "names_credentials_or_name_hashes_exported": False}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    assert not args.output.exists(), "fresh output required"
    args.output.parent.mkdir(parents=True, exist_ok=False)
    result = {"id": "P42-pair436c-identity1576", "time_unix": time.time(),
              "identity_preflight_passed": True,
              "roles": [qualify(role, args.output) for role in ("subject", "observer")],
              "scope": "Read-only actual complete per-connection prefixes; no controller/PINE/input, profile/source edit or native/admission/Inspect-grade inference."}
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(result))


if __name__ == "__main__":
    main()
