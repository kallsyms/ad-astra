#!/usr/bin/env python3
"""Private exact-account Glimmer Value fixture, separate from native publication."""

import argparse
import hashlib
import json
import re
import sqlite3
from pathlib import Path

import dye_fixture


EVIDENCE = Path("/run/evidence/cases/eq-glimmer-001")
GLIMMER = 3159615086
CATALOG_SHA = "01cf37bec3ae4acaa00e46b8488668eb8604bcd003aefa31b719ba27f1cadd96"


def sha(value):
    return hashlib.sha256(value).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=("capture", "value", "restore"))
    parser.add_argument("--value", type=int, choices=(50, 73))
    parser.add_argument("--session-id", required=True)
    parser.add_argument("--case-id", required=True)
    args = parser.parse_args()
    if not re.fullmatch(r"[A-Za-z0-9_-]{1,90}", args.case_id):
        parser.error("bounded unique case ID required")
    if (args.action == "value") != (args.value is not None):
        parser.error("only value requires a bounded balance")
    EVIDENCE.mkdir(parents=True, exist_ok=True)
    receipt_path = EVIDENCE / (args.case_id + "-db-receipt.json")
    baseline_path = EVIDENCE / "currency-baseline.json"
    if receipt_path.exists() or (args.action == "capture") == baseline_path.exists():
        raise SystemExit("fresh request and valid baseline lifecycle required")
    catalog = Path("/run/lock-source/v2/internal/investment/api_items.json").read_bytes()
    if sha(catalog) != CATALOG_SHA:
        raise SystemExit("exact catalog required")
    definition = next(r for r in json.loads(catalog)["items"] if r["itemHash"] == GLIMMER)
    if (definition["rawBAPKind"], definition["bucketTypeHash"], definition["maxStackSize"], definition["itemTypeName"]) != (33637, 2689798308, 25000, "Currency"):
        raise SystemExit("exact native Glimmer definition required")
    dye_fixture.CASE = EVIDENCE.name
    inspection = dye_fixture.inspect(args.session_id, args.case_id, "-inspect")
    connection = sqlite3.connect("/run/server/server.sqlite", isolation_level=None)
    connection.row_factory = sqlite3.Row
    connection.execute("BEGIN IMMEDIATE")
    try:
        held = dye_fixture.stable_context(dye_fixture.context(connection))
        profile = connection.execute("SELECT progression_json FROM characters WHERE id=?", ("titan-light8",)).fetchone()[0]
        held["progression_json_sha256"] = sha(profile.encode())
        currencies = [dict(row) for row in connection.execute("SELECT account_id,public_hash,value FROM account_currencies ORDER BY account_id,public_hash")]
        if len(currencies) != 1 or currencies[0]["account_id"] != "local-account" or currencies[0]["public_hash"] != GLIMMER:
            raise SystemExit("exact single owned Glimmer row required")
        before = currencies[0]["value"]
        if args.action == "capture":
            if before != 50:
                raise SystemExit("exact initial balance50 required")
            baseline = {"session_id": args.session_id, "held_context": held, "original_currencies": currencies,
                        "current_value": before, "definition": definition, "catalog_sha256": CATALOG_SHA}
            baseline_path.write_text(json.dumps(baseline, indent=2) + "\n")
            connection.rollback()
            print(json.dumps({"status": "captured", "db_committed": False, "balance": before,
                              "anchor_item_sha256": inspection["before_item_sha256"]}))
            return
        baseline = json.loads(baseline_path.read_text())
        if baseline["session_id"] != args.session_id or held != baseline["held_context"] or before != baseline["current_value"]:
            raise SystemExit("session, held fixture or exact balance changed")
        after = 50 if args.action == "restore" else args.value
        receipt = {"case_id": args.case_id, "expected_session_id": args.session_id,
            "source": "account_currencies.value -> identity.Currency.Value -> native account reference308 Meta0",
            "account_id": "local-account", "currency_hash": GLIMMER, "raw_kind": 33637,
            "before_value": before, "after_value": after, "db_committed": False,
            "whole_account_write_completed": False, "native_before_inspection": inspection,
            "fixture_source_sha256": sha(Path(__file__).read_bytes()),
            "assistance": "Disclosed private diagnostic balance; not earned/spent Glimmer"}
        with (EVIDENCE / "currency-db-journal.jsonl").open("a") as stream:
            stream.write(json.dumps(dict(receipt, status="planned")) + "\n")
        count = connection.execute("UPDATE account_currencies SET value=? WHERE account_id=? AND public_hash=? AND value=?",
            (after, "local-account", GLIMMER, before)).rowcount
        if count != 1:
            raise SystemExit("exact balance compare-and-set failed")
        connection.commit()
    except BaseException:
        connection.rollback()
        raise
    finally:
        connection.close()
    baseline["current_value"] = after
    baseline_path.write_text(json.dumps(baseline, indent=2) + "\n")
    receipt["db_committed"] = True
    receipt_path.write_text(json.dumps(receipt, indent=2) + "\n")
    with (EVIDENCE / "currency-db-journal.jsonl").open("a") as stream:
        stream.write(json.dumps(dict(receipt, status="db_committed_not_yet_published")) + "\n")
    print(json.dumps({"receipt": str(receipt_path), "db_committed": True, "whole_account_write_completed": False,
        "before_value": before, "after_value": after, "anchor_item_sha256": inspection["before_item_sha256"]}))


if __name__ == "__main__":
    main()
