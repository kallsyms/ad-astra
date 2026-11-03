#!/usr/bin/env python3
"""Merge the two stopped, hash-pinned Tower fixtures into a NEW test database.

This deliberately handles only the audited fixture tables. It refuses unexpected
durable state rather than guessing how to rewrite another ownership relation.
Inputs are opened immutable/read-only; no RPCN secrets enter the receipt.
"""
import argparse
import hashlib
import json
import secrets
import sqlite3
from pathlib import Path

import yaml


TRANSIENT = {
    "activity_sessions": "closed activity admissions do not survive a new server",
    "login_sessions": "old login credentials do not survive fixture transport",
    "login_session_keys": "old login encryption keys do not survive fixture transport",
    "resource_sequences": "resource sequence counters belong to old sessions",
}
DURABLE = [
    "accounts", "characters", "character_inventory_state", "containers", "items",
    "selected_item_references", "character_equipment", "item_talent_state",
    "account_currencies", "account_preferences", "account_history", "account_offers",
]
SPECIAL = {"runtime_key_high_water", "schema_migrations"}
ID_COLUMNS = {
    "id", "account_id", "owner_account_id", "character_id",
    "selected_character_id", "item_id",
}


def digest(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def connect_readonly(path):
    con = sqlite3.connect(path.resolve().as_uri() + "?mode=ro&immutable=1", uri=True)
    con.row_factory = sqlite3.Row
    return con


def counts(con):
    tables = [row[0] for row in con.execute(
        "SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'"
    )]
    return {table: con.execute(f'SELECT count(*) FROM "{table}"').fetchone()[0]
            for table in sorted(tables)}


def records(con, table):
    return [dict(row) for row in con.execute(f'SELECT * FROM "{table}"')]


def schema(con):
    return list(con.execute(
        "SELECT type,name,tbl_name,sql FROM sqlite_master "
        "WHERE name NOT LIKE 'sqlite_%' ORDER BY type,name"
    ))


def rewrite_json(value, ids, keys, field=None):
    # `source` is an authored fixture label, not a character-ID reference.
    if isinstance(value, str):
        return value if field == "source" else keys.get(value, ids.get(value, value))
    if isinstance(value, list):
        return [rewrite_json(child, ids, keys, field) for child in value]
    if isinstance(value, dict):
        # Alias dictionary keys retain the original seed keys by design.
        return {key: rewrite_json(child, ids, keys, key) for key, child in value.items()}
    return value


def insert(con, table, row):
    columns = ",".join(f'"{name}"' for name in row)
    marks = ",".join("?" for _ in row)
    con.execute(f'INSERT INTO "{table}" ({columns}) VALUES ({marks})', tuple(row.values()))


def require(condition, message):
    if not condition:
        raise ValueError(message)


def merge(args):
    require(not args.destination.exists(), "destination must not already exist")
    expected_hashes = [args.environment_sha256, args.presentation_sha256]
    inputs = [args.environment, args.presentation]
    require([digest(path) for path in inputs] == expected_hashes, "source hash mismatch")
    sources = [connect_readonly(path) for path in inputs]
    before = [counts(con) for con in sources]
    require([tuple(row) for row in schema(sources[0])] ==
            [tuple(row) for row in schema(sources[1])], "fixture schemas differ")
    for lane, table_counts in zip(["environment", "presentation"], before):
        unknown = {name: count for name, count in table_counts.items()
                   if count and name not in {*DURABLE, *TRANSIENT, *SPECIAL}}
        require(not unknown, f"unexpected nonempty tables in {lane}: {unknown}")
    migrations = [records(source, "schema_migrations") for source in sources]
    migration_identity = lambda rows: sorted((row["version"], row["name"]) for row in rows)
    require(migration_identity(migrations[0]) == migration_identity(migrations[1]),
            "schema migration versions/names differ")
    names = []
    for lane in ["environment", "presentation"]:
        private_profile = args.original_root / lane / "client/rpcs3/rpcn.yml"
        name = yaml.safe_load(private_profile.read_text())["NPID"]
        require(isinstance(name, str) and bool(name), "RPCN username missing")
        names.append(name)
    require(names[0] != names[1], "the two profiles must have distinct RPCN identities")

    guest = sources[1]
    account = records(guest, "accounts")
    require(len(account) == 1 and account[0]["id"] == "local-account", "unexpected source account")
    characters, items = records(guest, "characters"), records(guest, "items")
    ids = {"local-account": "presentation-shared"}
    for row in [*characters, *items, *records(guest, "containers")]:
        require(row["id"] not in ids, "source ID namespace collision")
        ids[row["id"]] = "presentation-shared:" + row["id"]
    old_keys = [account[0]["parent_key_hex"],
                *[row["runtime_key_hex"] for row in [*characters, *items]]]
    require(len(old_keys) == len(set(old_keys)), "source runtime key collision")
    keys = {}
    for key in old_keys:
        value = int(key, 16) + args.key_offset
        require(value >> 60 == int(key, 16) >> 60, "runtime resource type would change")
        keys[key] = f"{value:016x}"

    args.destination.parent.mkdir(parents=True, exist_ok=True)
    # Atomically reserve the new path, including on a failed/repeated invocation.
    with args.destination.open("xb"):
        pass
    output = sqlite3.connect(args.destination)
    output.row_factory = sqlite3.Row
    expected_rows = {}
    try:
        sources[0].backup(output)
        output.execute("PRAGMA foreign_keys=ON")
        output.execute("BEGIN IMMEDIATE")
        output.execute("PRAGMA defer_foreign_keys=ON")
        for table in TRANSIENT:
            output.execute(f'DELETE FROM "{table}"')
        output.execute("UPDATE accounts SET display_name=?", (names[0],))
        for table in DURABLE:
            expected_rows[table] = records(output, table)
            for original in records(guest, table):
                row = dict(original)
                for column, value in row.items():
                    if column in ID_COLUMNS and value in ids:
                        row[column] = ids[value]
                    elif column in {"parent_key_hex", "runtime_key_hex"} and value in keys:
                        row[column] = keys[value]
                    elif column.endswith("_json") and isinstance(value, str):
                        transformed = rewrite_json(json.loads(value), ids, keys)
                        if table == "characters" and column == "progression_json":
                            aliases = transformed.setdefault("fixture_runtime_key_aliases", {})
                            for item in items:
                                if item["character_id"] == original["id"]:
                                    aliases[item["runtime_key_hex"]] = keys[item["runtime_key_hex"]]
                        row[column] = json.dumps(transformed, sort_keys=True, separators=(",", ":"))
                if table == "accounts":
                    row["display_name"] = names[1]
                    # Distinct local fixture token; no old login session/key is copied.
                    row["service_token_hex"] = secrets.token_hex(8)
                insert(output, table, row)
                expected_rows[table].append(row)
        for resource_type in [2, 6]:
            candidates = [row["last_key"] for src in sources
                          for row in records(src, "runtime_key_high_water")
                          if row["resource_type"] == resource_type]
            candidates.extend(int(value, 16) for value in keys.values()
                              if int(value, 16) >> 60 == resource_type)
            output.execute("INSERT INTO runtime_key_high_water VALUES (?,?) "
                           "ON CONFLICT(resource_type) DO UPDATE SET last_key=excluded.last_key",
                           (resource_type, max(candidates)))
        require(not list(output.execute("PRAGMA foreign_key_check")), "foreign key violation")
        require(output.execute("SELECT count(*) FROM accounts a LEFT JOIN characters c "
                               "ON a.selected_character_id=c.id AND a.id=c.account_id "
                               "WHERE c.id IS NULL").fetchone()[0] == 0,
                "selected character is not owned by its account")
        require(output.execute("SELECT count(*) FROM character_equipment e JOIN characters c "
                               "ON c.id=e.character_id JOIN items i ON i.id=e.item_id "
                               "WHERE i.owner_account_id!=c.account_id OR i.character_id!=c.id"
                               ).fetchone()[0] == 0, "equipment ownership mismatch")
        require(output.execute("SELECT count(*) FROM selected_item_references r JOIN characters c "
                               "ON c.id=r.character_id JOIN items i ON i.runtime_key_hex=r.runtime_key_hex "
                               "WHERE i.owner_account_id!=c.account_id OR i.character_id!=c.id"
                               ).fetchone()[0] == 0, "selected item ownership mismatch")
        all_keys = [row[0] for row in output.execute("SELECT parent_key_hex FROM accounts UNION ALL "
                                                   "SELECT runtime_key_hex FROM characters UNION ALL "
                                                   "SELECT runtime_key_hex FROM items")]
        require(len(all_keys) == len(set(all_keys)), "runtime key collision after merge")
        for table, expected in expected_rows.items():
            normalized = lambda rows: sorted(json.dumps(row, sort_keys=True) for row in rows)
            require(normalized(records(output, table)) == normalized(expected),
                    f"durable row preservation mismatch: {table}")
        after = counts(output)
        require(all(after[table] == before[0][table] + before[1][table] for table in DURABLE),
                "durable row count mismatch")
        require(all(after[table] == 0 for table in TRANSIENT), "transient state retained")
        output.commit()
        require(output.execute("PRAGMA integrity_check").fetchone()[0] == "ok", "integrity check failed")
    finally:
        output.close()
        for source in sources:
            source.close()
    require([digest(path) for path in inputs] == expected_hashes, "input changed during merge")
    receipt = {
        "scope": "fresh offline shared Tower fixture; no gameplay verification",
        "inputs": [{"lane": lane, "path": str(path), "sha256": sha, "all_table_counts": count}
                   for lane, path, sha, count in zip(["environment", "presentation"], inputs, expected_hashes, before)],
        "destination": str(args.destination), "sha256": digest(args.destination),
        "all_table_counts_after": after, "copied_durable_tables": DURABLE,
        "schema_migrations": "same version/name set; retain environment application timestamps once",
        "omitted_transient_tables": TRANSIENT, "presentation_id_map": ids,
        "presentation_runtime_key_map": keys, "key_offset": args.key_offset,
        "allowed_changes": ["namespace and embedded runtime references", "fixture key aliases",
                            "display names match the two assigned RPCN usernames",
                            "fresh presentation local service token, omitted from receipt",
                            "runtime key allocation high-water maxima", "closed transient state omitted"],
        "checks": {"source_hashes_unchanged": True, "every_durable_row_matches_expected_transform": True,
                   "foreign_keys": True, "integrity": True, "runtime_keys_disjoint": True,
                   "selected_character_ownership": True, "equipment_ownership": True,
                   "selected_item_ownership": True},
    }
    args.receipt.write_text(json.dumps(receipt, indent=2) + "\n")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ["environment", "presentation", "destination", "receipt", "original-root"]:
        parser.add_argument("--" + name, type=Path, required=True)
    for name in ["environment-sha256", "presentation-sha256"]:
        parser.add_argument("--" + name, required=True)
    parser.add_argument("--key-offset", type=lambda value: int(value, 0), default=0x100000000)
    args = parser.parse_args()
    require(args.key_offset > 0, "key offset must be positive")
    merge(args)


if __name__ == "__main__":
    main()
