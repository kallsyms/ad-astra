#!/usr/bin/env python3
"""Clone an authorized disposable account DB with the three expansion offers enabled."""

from __future__ import annotations

import argparse
import hashlib
import json
from pathlib import Path
import sqlite3


# Exact installed 1.24 offer rows, independently retained in
# captures/ps3/analysis/20261008-strike-inventory/account-expansion-offer-join.json.
EXPANSION_OFFERS = {222: "The Dark Below", 223: "House of Wolves", 248: "The Taken King"}
CLEAN_RUNTIME_TABLES = (
    "game_instances", "activity_awards", "activity_pending_rewards",
    "activity_pending_stack_awards", "activity_sessions", "activity_checkpoints",
)


def table_digests(connection: sqlite3.Connection) -> dict[str, str]:
    result = {}
    tables = connection.execute(
        "SELECT name FROM sqlite_master WHERE type='table' ORDER BY name"
    ).fetchall()
    for (name,) in tables:
        quoted_name = '"' + name.replace('"', '""') + '"'
        rows = connection.execute("SELECT * FROM " + quoted_name).fetchall()
        encoded = sorted(repr(row) for row in rows)
        result[name] = hashlib.sha256("\n".join(encoded).encode()).hexdigest()
    return result


def prepare(source: Path, output: Path, account: str, require_clean_runtime: bool) -> dict:
    if not source.is_file() or output.exists() or source.resolve() == output.resolve():
        raise ValueError("source must exist and output must be a new independent path")
    output.parent.mkdir(parents=True, exist_ok=True)
    original = sqlite3.connect(source.resolve().as_uri() + "?mode=ro", uri=True)
    clone = None
    try:
        if original.execute("PRAGMA foreign_key_check").fetchall():
            raise ValueError("source has foreign key violations")
        if original.execute("PRAGMA integrity_check").fetchone()[0] != "ok":
            raise ValueError("source integrity check failed")
        if require_clean_runtime:
            for table in CLEAN_RUNTIME_TABLES:
                if original.execute("SELECT count(*) FROM " + table).fetchone()[0]:
                    raise ValueError("source runtime is not clean: " + table)
        if original.execute("SELECT count(*) FROM accounts WHERE id=?", (account,)).fetchone()[0] != 1:
            raise ValueError("exact account is absent")
        row = original.execute("SELECT state_hex FROM account_offers WHERE account_id=?", (account,)).fetchone()
        if row is None:
            raise ValueError("a complete trusted offer baseline is required")
        before = bytes.fromhex(row[0])
        if len(before) != 256 or any(value > 3 for value in before):
            raise ValueError("invalid complete native two-bit offer baseline")
        before_tables = table_digests(original)
        before_rows = original.execute("SELECT account_id,state_hex FROM account_offers ORDER BY account_id").fetchall()
        clone = sqlite3.connect(output)
        original.backup(clone)
        clone.execute("PRAGMA foreign_keys=ON")
        after = bytearray(before)
        for slot in EXPANSION_OFFERS:
            after[slot] = 3
        clone.execute("BEGIN IMMEDIATE")
        changed = clone.execute(
            "UPDATE account_offers SET state_hex=? WHERE account_id=? AND state_hex=?",
            (after.hex(), account, row[0]),
        ).rowcount
        if changed != 1:
            raise ValueError("offer compare-and-swap failed")
        clone.commit()
        after_tables = table_digests(clone)
        unchanged = {name: value for name, value in before_tables.items() if name != "account_offers"}
        if unchanged != {name: value for name, value in after_tables.items() if name != "account_offers"}:
            raise ValueError("a non-offer table changed")
        expected_rows = [(key, after.hex() if key == account else state) for key, state in before_rows]
        if clone.execute("SELECT account_id,state_hex FROM account_offers ORDER BY account_id").fetchall() != expected_rows:
            raise ValueError("another account's offers changed")
        if clone.execute("PRAGMA foreign_key_check").fetchall():
            raise ValueError("output has foreign key violations")
        if clone.execute("PRAGMA integrity_check").fetchone()[0] != "ok":
            raise ValueError("output integrity check failed")
        clone.close()
        clone = None
        return {
            "source": str(source), "output": str(output), "account": account,
            "policy": "explicitly authorized fully unlocked disposable test account",
            "mapping_fixture": "captures/ps3/analysis/20261008-strike-inventory/account-expansion-offer-join.json",
            "offers": [{"slot": slot, "name": name, "before": before[slot], "after": 3} for slot, name in EXPANSION_OFFERS.items()],
            "changed_slots": [slot for slot in range(256) if before[slot] != after[slot]],
            "unchanged_non_offer_tables": len(unchanged), "other_accounts_unchanged": True,
            "foreign_key_errors": 0, "integrity_check": "ok",
            "require_clean_runtime": require_clean_runtime,
            "output_sha256": hashlib.sha256(output.read_bytes()).hexdigest(),
        }
    except Exception:
        if clone is not None:
            clone.close()
        output.unlink(missing_ok=True)
        raise
    finally:
        original.close()


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", required=True, type=Path)
    parser.add_argument("--output", required=True, type=Path)
    parser.add_argument("--account", required=True)
    parser.add_argument("--receipt", required=True, type=Path)
    parser.add_argument("--require-clean-runtime", action="store_true")
    args = parser.parse_args()
    if args.receipt.exists():
        parser.error("receipt must be a new path")
    receipt = prepare(args.source, args.output, args.account, args.require_clean_runtime)
    args.receipt.parent.mkdir(parents=True, exist_ok=True)
    args.receipt.write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps(receipt, indent=2))


if __name__ == "__main__":
    main()
