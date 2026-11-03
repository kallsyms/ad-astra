#!/usr/bin/env python3
"""Audit a disposable current-store migration of the reviewed Rewards copy."""

from collections import Counter
import hashlib
import json
from pathlib import Path
import sqlite3
import subprocess


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation")
EVIDENCE = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/trial-001/server/P04-fixture-001")
ORIGINAL = ROOT / "server/rewards-restoration-001.sqlite"
CURRENT = ROOT / "server/rewards-restoration-001-current.sqlite"
ORIGINAL_SHA = "104740600dab098306e29893cdf3d123a89fd0898dec311d3791a908731b6daa"
BINARY = ROOT / "bin/check-rewards-fixture-001"


def sha(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def quote(name):
    return '"' + name.replace('"', '""') + '"'


def rows(connection, table, columns):
    # The freshly generated local service token is deliberately excluded from
    # row comparison, hashing and output. No old credential tables were copied.
    columns = [column for column in columns if not (table == "accounts" and column == "service_token_hex")]
    values = connection.execute("SELECT " + ",".join(map(quote, columns)) + " FROM " + quote(table))
    return Counter(tuple(row) for row in values)


def main():
    assert sha(ORIGINAL) == ORIGINAL_SHA
    assert not CURRENT.exists(), "Preserve the existing current-store copy"
    original = sqlite3.connect(ORIGINAL.as_uri() + "?mode=ro&immutable=1", uri=True)
    current = sqlite3.connect(CURRENT)
    original.backup(current)
    current.close()
    result = subprocess.run([str(BINARY), str(CURRENT)], capture_output=True, text=True, check=False)
    with (EVIDENCE / "current-projection.stdout.json").open("x") as stream:
        stream.write(result.stdout)
    with (EVIDENCE / "current-projection.stderr.txt").open("x") as stream:
        stream.write(result.stderr)
    current = sqlite3.connect(CURRENT)
    current.execute("PRAGMA wal_checkpoint(TRUNCATE)")
    current.close()
    current = sqlite3.connect(CURRENT.as_uri() + "?mode=ro&immutable=1", uri=True)
    old_tables = [row[0] for row in original.execute("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name")]
    new_tables = [row[0] for row in current.execute("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name")]
    audit = []
    for table in old_tables:
        old_columns = [row[1] for row in original.execute("PRAGMA table_info(" + quote(table) + ")")]
        new_columns = [row[1] for row in current.execute("PRAGMA table_info(" + quote(table) + ")")]
        assert set(old_columns) <= set(new_columns), "Old column removed: " + table
        before = rows(original, table, old_columns)
        after = rows(current, table, old_columns)
        audit.append({"table": table, "before_rows": sum(before.values()), "after_rows": sum(after.values()),
                      "missing_or_modified_old_rows": sum((before - after).values()),
                      "added_rows": sum((after - before).values()),
                      "added_columns": [column for column in new_columns if column not in old_columns]})
    added_tables = [{"table": table, "rows": current.execute("SELECT count(*) FROM " + quote(table)).fetchone()[0]}
                    for table in new_tables if table not in old_tables]
    integrity = current.execute("PRAGMA integrity_check").fetchone()[0]
    foreign_keys = list(current.execute("PRAGMA foreign_key_check"))
    report = {"scope": "offline current-store projection; no native rendering claim", "original": str(ORIGINAL),
              "original_sha256": ORIGINAL_SHA, "current": str(CURRENT), "current_sha256": sha(CURRENT),
              "binary": str(BINARY), "binary_sha256": sha(BINARY), "helper_returncode": result.returncode,
              "integrity": integrity, "foreign_key_errors": len(foreign_keys), "table_audit": audit,
              "added_tables": added_tables,
              "credential_policy": "No service-token bytes or individual credential hashes emitted; historical login/RPCN rows absent."}
    with (EVIDENCE / "current-qualification-audit.json").open("x") as stream:
        stream.write(json.dumps(report, indent=2) + "\n")
    assert sha(ORIGINAL) == ORIGINAL_SHA, "Original changed"
    assert result.returncode == 0, "Current-store projection failed; inspect preserved stderr"
    assert integrity == "ok" and not foreign_keys
    assert all(row["missing_or_modified_old_rows"] == 0 for row in audit), "Migration modified original rows"
    print(json.dumps({"helper_returncode": result.returncode, "current_sha256": report["current_sha256"],
                      "original_unchanged": True, "old_rows_preserved": True,
                      "changes": [row for row in audit if row["added_rows"] or row["added_columns"]],
                      "added_tables": added_tables, "audit": str(EVIDENCE / "current-qualification-audit.json")}))


if __name__ == "__main__":
    main()
