#!/usr/bin/env python3
"""Read consistent state from only the owned disposable Emblem database."""

import argparse
import hashlib
import json
import sqlite3
import time
from pathlib import Path


DATABASE = Path("/home/nickgregory/d1-visual-semantics-20261026/identity/server/emblem-display001/server.sqlite")


def encode(value):
    if isinstance(value, bytes):
        return {"bytes_hex": value.hex()}
    raise TypeError(type(value).__name__)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--stage", choices=["setup-baseline", "A", "B", "A2", "cleanup"], required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--backup", type=Path)
    args = parser.parse_args()
    if DATABASE.is_symlink() or not DATABASE.is_file() or args.output.exists():
        raise ValueError("exact owned existing database/exclusive output required")
    if args.backup is not None and args.backup.exists():
        raise ValueError("exclusive backup target required")
    if args.backup is not None and args.backup.parent != DATABASE.parent:
        raise ValueError("backup must use the owned native DB directory")
    start = time.time()
    db = sqlite3.connect(DATABASE.as_uri() + "?mode=ro", uri=True)
    db.execute("pragma query_only=on")
    db.execute("begin")
    try:
        names = [row[0] for row in db.execute("select name from sqlite_master where type='table'")]
        tables = {}
        for name in names:
            rows = db.execute('select * from "' + name + '"').fetchall()
            raw = json.dumps(sorted(rows, key=repr), default=encode, separators=(",", ":")).encode()
            tables[name] = {"rows": len(rows), "sha256": hashlib.sha256(raw).hexdigest()}
        retained = {}
        for name in ["characters", "items", "item_visual_state", "character_equipment", "item_talent_state",
                     "selected_item_references", "character_inventory_state", "reward_progressions", "account_history",
                     "account_preferences", "account_currencies"]:
            cursor = db.execute('select * from "' + name + '"')
            columns = [column[0] for column in cursor.description]
            retained[name] = [dict(zip(columns, row)) for row in cursor.fetchall()]
        if args.backup is not None:
            target = sqlite3.connect(args.backup)
            try:
                deadline = time.monotonic() + 5.0

                def progress(status, remaining, total):
                    if time.monotonic() >= deadline:
                        raise TimeoutError(f"backup deadline: status{status}/remaining{remaining}/total{total}")

                db.backup(target, pages=256, progress=progress, sleep=0.01)
            finally:
                target.close()
        result = {"stage": args.stage, "start": start, "end": time.time(), "database": str(DATABASE),
                  "tables": tables, "retained_nonsecret_state": retained,
                  "snapshot_kind": "SQLite read-only transaction including current WAL; no writes to source",
                  "backup_sha256": hashlib.sha256(args.backup.read_bytes()).hexdigest() if args.backup else None}
        with args.output.open("x") as stream:
            json.dump(result, stream, indent=2, default=encode)
            stream.write("\n")
    finally:
        db.rollback()
        db.close()
    print(json.dumps({"stage": args.stage, "output": str(args.output), "tables": len(tables)}))


if __name__ == "__main__":
    main()
