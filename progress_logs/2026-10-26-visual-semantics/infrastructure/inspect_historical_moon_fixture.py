#!/usr/bin/env python3
"""Read only closed historical DB shape/state, never account credentials."""

import base64
import hashlib
import json
from pathlib import Path
import re
import sqlite3
import subprocess
from urllib.parse import quote


NATIVE = Path("/home/nickgregory/d1-sleeper-warsats-20261015")
NAS = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/moon-fixture-qualification-002")
CANDIDATES = [
    NATIVE / "runtime/setup-before-solo.sqlite",
    NATIVE / "runtime/server.sqlite",
    NATIVE / "hud-linked-players-trial2/server-final.sqlite",
    Path("/mnt/srv/tmp/d1-sleeper-warsats-20261015/final-archive-2030/server-final-all-planets.sqlite"),
]


def sha(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def main():
    containers = json.loads(subprocess.check_output([
        "docker", "inspect", "d1-sleeper-warsats-server-20261015", "d1-sleeper-warsats-20261015",
    ]))
    assert all(not row["State"]["Running"] for row in containers), "Historical trial is active"
    NAS.mkdir(mode=0o700)
    report = {"scope": "Read-only closed DB/header/count inspection; no credentials/profile files read or copied; no container/profile/database mutation.",
              "correction": "Prior001 metadata pass counted JSON base64 characters as history entries. This pass decodes Go []uint8 base64 storage before counting. Prior receipt retained; no input changed.",
              "containers": [{"name": row["Name"], "running": row["State"]["Running"]} for row in containers],
              "databases": []}
    for path in CANDIDATES:
        assert path.is_file()
        before = sha(path)
        wal = Path(str(path) + "-wal")
        assert not wal.exists() or wal.stat().st_size == 0, "Uncheckpointed WAL"
        connection = sqlite3.connect("file:" + quote(str(path)) + "?mode=ro&immutable=1", uri=True)
        connection.row_factory = sqlite3.Row
        tables = [row[0] for row in connection.execute("SELECT name FROM sqlite_master WHERE type='table' ORDER BY name")]
        assert all(re.fullmatch(r"\w+", name) for name in tables)
        counts = {table: connection.execute('SELECT count(*) FROM "' + table + '"').fetchone()[0] for table in tables}
        characters = []
        for row in connection.execute("SELECT id,account_id,runtime_key_hex,class,race,gender,level,light,power,progression_json FROM characters"):
            state = json.loads(row["progression_json"])
            raw_history = state.get("native_history")
            history = list(base64.b64decode(raw_history, validate=True)) if isinstance(raw_history, str) else (raw_history or [])
            assert all(isinstance(value, int) and 0 <= value <= 3 for value in history)
            flags = state.get("unlock_flags") or {}
            values = state.get("native_values")
            character = {key: row[key] for key in ["id", "account_id", "runtime_key_hex", "class", "race", "gender", "level", "light", "power"]}
            character.update(
                native_history_entries=len(history),
                native_history_value_counts={str(value): history.count(value) for value in sorted(set(history))},
                explicit_unlock_entries=len(flags),
                explicit_unlock_value_counts={str(value): list(flags.values()).count(value) for value in sorted(set(flags.values()))},
                native_values_entries=len(values) if isinstance(values, list) else None,
                native_values_nonzero=sum(value != 0 for value in values) if isinstance(values, list) else None,
                initial_progression_entries=len(state.get("initial_progressions") or []),
            )
            characters.append(character)
        accounts = [dict(row) for row in connection.execute("SELECT id,selected_character_id FROM accounts")]
        integrity = connection.execute("PRAGMA integrity_check").fetchone()[0]
        foreign = list(connection.execute("PRAGMA foreign_key_check"))
        connection.close()
        assert sha(path) == before, "Original database changed during read"
        report["databases"].append({
            "path": str(path), "bytes": path.stat().st_size, "sha256": before,
            "table_counts": counts, "characters": characters, "accounts": accounts,
            "integrity": integrity, "foreign_key_failures": len(foreign), "unchanged": True,
        })
    profile = NATIVE / "client/profile"
    cache = profile / "cache"
    report["historical_profile"] = {
        "path": str(profile), "not_copied_or_opened": True,
        "cache_candidate": str(cache), "cache_exists": cache.is_dir(),
        "cache_immediate_entries": [path.name for path in cache.iterdir()][:40] if cache.exists() else [],
        "reuse_status": "Candidate only: qualify old runtime/codegen/cache key against current custom runtime before any isolated copy. Never copy the credential profile.",
    }
    output = NAS / "receipt.json"
    output.write_text(json.dumps(report, indent=2) + "\n")
    print(json.dumps({"receipt": str(output), "databases": [
        {"path": row["path"], "sha256": row["sha256"], "character_count": len(row["characters"]),
         "mapped_candidate": [c for c in row["characters"] if c["account_id"] == "pair-leader"]}
        for row in report["databases"]], "cache": report["historical_profile"]}))


if __name__ == "__main__":
    main()
