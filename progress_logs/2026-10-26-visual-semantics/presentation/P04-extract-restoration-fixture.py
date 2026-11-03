#!/usr/bin/env python3
"""Extract the reviewed Restoration tenant into a disposable offline copy."""

import argparse
import hashlib
import json
from pathlib import Path
import secrets
import sqlite3


SOURCE = Path("/home/nickgregory/d1-strikes-20261008/story-trials/restoration163-normal-20261010/accepted-orbit-backup/server.sqlite")
SOURCE_SHA = "8783f53888509fa19ac01ffb461db6f1116a314351a4f08ffb80fb259e5fdff3"
DEST = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation/server/rewards-restoration-001.sqlite")
EVIDENCE = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/trial-001/server/P04-fixture-001")
ACCOUNT = "generated-destination"
CHARACTER = "generated-destination:titan-light8"
OMIT = {
    "activity_sessions": "Closed network admissions are not transferred.",
    "resource_sequences": "Old connection/resource counters are not transferred.",
    "rpcn_identities": "Historical RPCN identities/keys are not transferred.",
    "login_sessions": "Historical login credentials are not transferred.",
    "login_session_keys": "Historical login encryption keys are not transferred.",
}
CHARACTER_TABLES = {
    "selected_item_references", "character_equipment", "character_inventory_state",
    "quest_progress", "quest_reward_claims", "activity_awards", "weekly_award_claims",
    "activity_checkpoints", "quest_acquisitions", "quest_fact_receipts", "item_talent_upgrades",
    "reward_progression_layouts", "reward_progressions",
}
ACCOUNT_TABLES = {"containers", "account_currencies", "account_preferences", "account_history", "account_offers"}
TRIGGERS = {
    "quest_progress_identity_changed", "pending_activity_reward_update",
    "pending_activity_reward_delete", "accounts_parent_required_insert",
    "accounts_parent_required_update",
}


def sha(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--execute", action="store_true")
    args = parser.parse_args()
    assert sha(SOURCE) == SOURCE_SHA
    src = sqlite3.connect(SOURCE.as_uri() + "?mode=ro&immutable=1", uri=True)
    src.row_factory = sqlite3.Row
    account = src.execute("SELECT * FROM accounts WHERE id=?", (ACCOUNT,)).fetchone()
    assert account and account["selected_character_id"] == CHARACTER
    assert src.execute("SELECT count(*) FROM characters WHERE account_id=?", (ACCOUNT,)).fetchone()[0] == 1
    assert src.execute("SELECT account_id FROM characters WHERE id=?", (CHARACTER,)).fetchone()[0] == ACCOUNT
    instances = [
        row["id"] for row in src.execute("SELECT id,state_json FROM game_instances")
        if json.loads(row["state_json"])["owner"] == ACCOUNT + "/" + CHARACTER
    ]
    assert instances
    tables = [row[0] for row in src.execute("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name")]
    selection, plan = {}, []
    for table in tables:
        total = src.execute('SELECT count(*) FROM "' + table + '"').fetchone()[0]
        query, params = None, []
        reason = ""
        if table in OMIT:
            reason = OMIT[table]
        elif table in {"schema_migrations", "runtime_key_high_water"}:
            query, reason = 'SELECT * FROM "' + table + '"', "Unchanged schema/allocator metadata; not another tenant's gameplay or credentials."
        elif table == "accounts":
            query, params, reason = "SELECT * FROM accounts WHERE id=?", [ACCOUNT], "Only the selected tenant; service_token_hex replaced with a fresh local token before insertion."
        elif table == "characters":
            query, params, reason = "SELECT * FROM characters WHERE id=? AND account_id=?", [CHARACTER, ACCOUNT], "Only its selected owned character."
        elif table == "items":
            query, params, reason = "SELECT * FROM items WHERE owner_account_id=?", [ACCOUNT], "Exact owned items; source tenant has one character."
        elif table in ACCOUNT_TABLES:
            query, params, reason = 'SELECT * FROM "' + table + '" WHERE account_id=?', [ACCOUNT], "Exact selected account rows."
        elif table in CHARACTER_TABLES:
            query, params, reason = 'SELECT * FROM "' + table + '" WHERE character_id=?', [CHARACTER], "Exact selected character rows; no other character."
        elif table == "item_talent_state":
            query, params, reason = "SELECT t.* FROM item_talent_state t JOIN items i ON i.id=t.item_id WHERE i.owner_account_id=?", [ACCOUNT], "Exact talent state of retained owned items."
        elif table == "quest_progress_events":
            query = "SELECT e.* FROM quest_progress_events e JOIN quest_progress q ON q.runtime_key_hex=e.runtime_key_hex WHERE q.character_id=?"
            params, reason = [CHARACTER], "Exact event receipts for the retained character's quest progress keys; no other tenant events."
        elif table == "game_instances":
            query = "SELECT * FROM game_instances WHERE id IN(" + ",".join("?" for _ in instances) + ")"
            params, reason = instances, "Only snapshots whose typed owner exactly equals the retained account/character."
        elif table in {"game_events", "game_event_receipts"}:
            query = 'SELECT * FROM "' + table + '" WHERE instance_id IN(' + ",".join("?" for _ in instances) + ")"
            params, reason = instances, "Only durable events/receipts for those retained owned instances."
        elif total:
            raise RuntimeError("Unreviewed nonempty source table: " + table)
        else:
            reason = "Empty source table; schema retained without invented rows."
        rows = [dict(row) for row in src.execute(query, params)] if query else []
        selection[table] = rows
        plan.append({"table": table, "source_rows": total, "retained_rows": len(rows),
                     "omitted_rows": total - len(rows), "reason": reason, "selection_sql": query})
    EVIDENCE.mkdir(parents=True, exist_ok=True)
    report = {
        "source": str(SOURCE), "source_sha256": SOURCE_SHA, "destination": str(DEST),
        "account_map": {ACCOUNT: ACCOUNT}, "character_map": {CHARACTER: CHARACTER},
        "gameplay_identity_policy": "Retain account, character, parent/runtime/item/container keys and all gameplay JSON byte-for-byte; no blanket JSON rewrites or new unlock/grant/completion.",
        "credential_policy": "No historical RPCN/login/key rows inserted; original account service token is replaced by a fresh local token, never printed or hashed separately.",
        "table_plan": plan, "serving_or_helper_launch": False,
    }
    plan_path = EVIDENCE / ("plan-execute.json" if args.execute else "plan-dryrun.json")
    with plan_path.open("x") as stream:
        stream.write(json.dumps(report, indent=2) + "\n")
    if not args.execute:
        print(json.dumps({"plan": str(plan_path), "retained_tables": [row for row in plan if row["retained_rows"]]}))
        return
    assert not DEST.exists(), "Preserve existing fixture"
    with DEST.open("xb"):
        pass
    dst = sqlite3.connect(DEST)
    dst.row_factory = sqlite3.Row
    dst.execute("PRAGMA foreign_keys=OFF")
    schema = list(src.execute("SELECT type,name,sql FROM sqlite_master WHERE sql IS NOT NULL AND name NOT LIKE 'sqlite_%' ORDER BY CASE type WHEN 'table' THEN 0 ELSE 1 END,name"))
    assert all(row["type"] in {"table", "index", "trigger"} for row in schema), "Unexpected schema object"
    assert {row["name"] for row in schema if row["type"] == "trigger"} == TRIGGERS
    for row in schema:
        if row["type"] == "table":
            dst.execute(row["sql"])
    dst.execute("BEGIN")
    for table, rows in selection.items():
        for original in rows:
            row = dict(original)
            if table == "accounts":
                row["service_token_hex"] = secrets.token_hex(8)
            names = ",".join('"' + key + '"' for key in row)
            dst.execute('INSERT INTO "' + table + '" (' + names + ") VALUES(" + ",".join("?" for _ in row) + ")", tuple(row.values()))
    for row in schema:
        if row["type"] in {"index", "trigger"}:
            dst.execute(row["sql"])
    dst.commit()
    dst.execute("PRAGMA foreign_keys=ON")
    assert not list(dst.execute("PRAGMA foreign_key_check")), "Foreign key failure"
    assert dst.execute("PRAGMA integrity_check").fetchone()[0] == "ok"
    comparisons = {}
    for table, expected in selection.items():
        actual = [dict(row) for row in dst.execute('SELECT * FROM "' + table + '"')]
        if table == "accounts":
            expected = [{key: value for key, value in row.items() if key != "service_token_hex"} for row in expected]
            actual = [{key: value for key, value in row.items() if key != "service_token_hex"} for row in actual]
        stable = lambda rows: sorted(json.dumps(row, sort_keys=True) for row in rows)
        assert stable(actual) == stable(expected), table + " content mismatch"
        comparisons[table] = True
    assert dst.execute("SELECT count(*) FROM accounts").fetchone()[0] == 1
    assert dst.execute("SELECT count(*) FROM characters").fetchone()[0] == 1
    keys = {(row["character_id"], row["runtime_key_hex"]) for row in selection["items"]}
    assert all((row["character_id"], row["runtime_key_hex"]) in keys for row in selection["selected_item_references"])
    item_owners = {row["id"]: (row["character_id"], row["bucket"]) for row in selection["items"]}
    assert all(item_owners[row["item_id"]] == (row["character_id"], row["bucket"])
               for row in selection["character_equipment"])
    assert all(not selection[table] for table in OMIT)
    dst.close()
    assert sha(SOURCE) == SOURCE_SHA
    report.update(status="passed", destination_sha256=sha(DEST), destination_bytes=DEST.stat().st_size,
                  integrity="ok", foreign_key_failures=0, all_retained_gameplay_rows_identical=True,
                  retained_table_comparisons=comparisons, fresh_local_service_token=True,
                  preserved_trigger_names=sorted(TRIGGERS),
                  source_unchanged=True, schema_note="Historical schema retained; current typed-store migration/projection qualification is a separate stopped-copy check before binding.")
    with (EVIDENCE / "receipt.json").open("x") as stream:
        stream.write(json.dumps(report, indent=2) + "\n")
    print(json.dumps({key: report[key] for key in ["status", "destination", "destination_sha256", "destination_bytes", "integrity", "foreign_key_failures"]}))


if __name__ == "__main__":
    main()
