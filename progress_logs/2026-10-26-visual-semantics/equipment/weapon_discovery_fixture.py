#!/usr/bin/env python3
"""Private special/heavy discovery preparation with exact catalog and JSON guards."""

import argparse
import base64
import hashlib
import json
import re
import sqlite3
import subprocess
import sys
from pathlib import Path


EVIDENCE = Path("/run/evidence/cases/eq-weapon-discovery-prerequisite-001")
CHARACTER = "titan-light8"
ANCHOR = "60000019d4484597"
SOURCE_SLOT = None
TARGETS = {"special": (616, 2506, "0xabd23e19", "0x09ca"),
           "heavy": (614, 2504, "0x6c866175", "0x09c8")}


def inspect(session, case_id):
    args = [sys.executable, "/run/submit_item_request.py", "--case-id", case_id + "-inspect",
            "--evidence-case", EVIDENCE.name, "--session-id", session, "--character-id", CHARACTER,
            "--runtime-key", ANCHOR, "--domain", "equipment_operation", "--action", "inspect"]
    result = json.loads(subprocess.check_output(args, text=True))
    if result["status"] != "observed" or result.get("error"):
        raise SystemExit("owned current-session inspection failed")
    return result


def main():
    global EVIDENCE, SOURCE_SLOT
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=("capture", "legacy", "restore"))
    parser.add_argument("--bucket", choices=tuple(TARGETS), required=True)
    parser.add_argument("--value", type=int, choices=(3, 7))
    parser.add_argument("--session-id", required=True)
    parser.add_argument("--case-id", required=True)
    parser.add_argument("--evidence-case", default=EVIDENCE.name)
    parser.add_argument("--capture-legacy", type=int, choices=(3, 7))
    args = parser.parse_args()
    SOURCE_SLOT, runtime_id, public_hash, runtime_hex = TARGETS[args.bucket]
    if not re.fullmatch(r"[A-Za-z0-9_-]{1,90}", args.case_id):
        parser.error("bounded case ID required")
    if (args.action == "legacy") != (args.value is not None):
        parser.error("only legacy requires a value")
    if not re.fullmatch(r"[A-Za-z0-9_-]{1,90}", args.evidence_case):
        parser.error("bounded evidence case required")
    if args.action != "capture" and args.capture_legacy is not None:
        parser.error("capture-legacy only qualifies a fresh capture")
    EVIDENCE = EVIDENCE.parent / args.evidence_case
    EVIDENCE.mkdir(parents=True, exist_ok=True)
    baseline_path = EVIDENCE / "history-baseline.json"
    receipt_path = EVIDENCE / (args.case_id + "-db-receipt.json")
    if receipt_path.exists() or (args.action == "capture") == baseline_path.exists():
        raise SystemExit("fresh case ID and correct baseline lifecycle required")
    source = Path("/run/lock-source/v2/internal/investment")
    expected = {"inventory_unlocks.json": "d5732ec3d7271667a8bd5327eb789e64f92cdf37c8547c2f3c4c754d8da733c5",
                "unlock_flags_generated.go": "8e2639ddd213b6c8ed7d5d903463fe46235dad20f8a24eef4ff6d60a0359178c"}
    for name, wanted in expected.items():
        if hashlib.sha256((source / name).read_bytes()).hexdigest() != wanted:
            raise SystemExit("exact discovery catalog changed")
    flags = re.findall(r"\{PublicHash: (0x[0-9a-f]+), RuntimeID: (0x[0-9a-f]+)\}", (source / "unlock_flags_generated.go").read_text())
    if flags[SOURCE_SLOT] != (public_hash, runtime_hex):
        raise SystemExit("exact source/runtime mapping changed")
    native_inspection = inspect(args.session_id, args.case_id)
    connection = sqlite3.connect("/run/server/server.sqlite", isolation_level=None)
    connection.row_factory = sqlite3.Row
    connection.execute("BEGIN IMMEDIATE")
    try:
        row = connection.execute("SELECT account_id,runtime_key_hex,progression_json FROM characters WHERE id=?", (CHARACTER,)).fetchone()
        selected = connection.execute("SELECT selected_character_id FROM accounts WHERE id=?", ("local-account",)).fetchone()[0]
        if row["account_id"] != "local-account" or row["runtime_key_hex"] != "200000000ef35ec8" or selected != CHARACTER:
            raise SystemExit("exact selected owned Titan required")
        raw = row["progression_json"]
        profile = json.loads(raw)
        history = profile.get("native_history")
        history = list(base64.b64decode(history, validate=True)) if isinstance(history, str) else history
        if len(history) != 2048 or history[SOURCE_SLOT] != 1:
            raise SystemExit("original known-false native weapon discovery source must remain fixed")
        if args.action == "capture":
            if profile.get("unlock_flags", {}).get(str(SOURCE_SLOT)) != args.capture_legacy:
                raise SystemExit("original weapon discovery override differs from explicit capture context")
            baseline = {"session_id": args.session_id, "original_json": raw, "current_json": raw,
                        "source_slot": SOURCE_SLOT, "runtime_id": runtime_id, "catalog_hashes": expected,
                        "captured_legacy_value": args.capture_legacy}
            baseline_path.write_text(json.dumps(baseline, indent=2) + "\n")
            connection.rollback()
            print(json.dumps({"status": "captured", "db_committed": False, "native_history": 1}))
            return
        baseline = json.loads(baseline_path.read_text())
        if baseline["session_id"] != args.session_id or raw != baseline["current_json"]:
            raise SystemExit("session or exact progression JSON changed since capture")
        if args.action == "restore":
            next_raw = baseline["original_json"]
        else:
            profile.setdefault("unlock_flags", {})[str(SOURCE_SLOT)] = args.value
            next_raw = json.dumps(profile, separators=(",", ":"))
        next_profile = json.loads(next_raw)
        next_legacy = next_profile.get("unlock_flags", {}).get(str(SOURCE_SLOT))
        receipt = {"case_id": args.case_id, "expected_session_id": args.session_id,
                   "source_slot": SOURCE_SLOT, "action": args.action, "requested_legacy_value": args.value,
                   "projected_native_value": next_legacy >> 1 if next_legacy is not None else 1,
                   "before_json_sha256": hashlib.sha256(raw.encode()).hexdigest(),
                   "after_json_sha256": hashlib.sha256(next_raw.encode()).hexdigest(),
                   "db_committed": False, "whole_history_write_completed": False,
                   "native_inspection": native_inspection,
                   "fixture_source_sha256": hashlib.sha256(Path(__file__).read_bytes()).hexdigest(),
                   "assistance": "Disclosed private discovery prerequisite; no earned acquisition or all-history grant"}
        with (EVIDENCE / "history-db-journal.jsonl").open("a") as stream:
            stream.write(json.dumps(dict(receipt, status="planned")) + "\n")
        changed = connection.execute("UPDATE characters SET progression_json=? WHERE id=? AND progression_json=?", (next_raw, CHARACTER, raw)).rowcount
        if changed != 1:
            raise SystemExit("exact progression compare-and-set failed")
        connection.commit()
    except BaseException:
        connection.rollback()
        raise
    finally:
        connection.close()
    baseline["current_json"] = next_raw
    baseline_path.write_text(json.dumps(baseline, indent=2) + "\n")
    receipt["db_committed"] = True
    receipt_path.write_text(json.dumps(receipt, indent=2) + "\n")
    with (EVIDENCE / "history-db-journal.jsonl").open("a") as stream:
        stream.write(json.dumps(dict(receipt, status="db_committed_not_yet_published")) + "\n")
    print(json.dumps({"receipt": str(receipt_path), "db_committed": True,
                      "whole_history_write_completed": False,
                      "projected_native_value": receipt["projected_native_value"]}))


if __name__ == "__main__":
    main()
