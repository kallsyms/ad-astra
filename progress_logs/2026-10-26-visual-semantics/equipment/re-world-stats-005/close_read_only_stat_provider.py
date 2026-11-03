"""Preserve closed, owned canary evidence; never start or control a process."""

import hashlib
import json
from pathlib import Path
import shutil
import sqlite3

from prepare_read_only_stat_provider import CASE, ROOT, SOURCE, require_held_item, schema_rows
from prepare_native_channel_trial_002 import stopped, table_hashes


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    states = stopped()
    target = CASE / "closed-server.sqlite"
    if target.exists() or (CASE / "closure-receipt.json").exists():
        raise RuntimeError("refuse existing closed evidence")
    live = sqlite3.connect("file:" + str(CASE / "server.sqlite") + "?mode=ro", uri=True)
    closed = sqlite3.connect(target)
    live.backup(closed)
    live_tables = table_hashes(live)
    if table_hashes(closed) != live_tables or schema_rows(closed) != schema_rows(live):
        raise RuntimeError("closed backup rows/schema differ")
    if closed.execute("PRAGMA integrity_check").fetchone() != ("ok",):
        raise RuntimeError("closed backup integrity failed")
    if closed.execute("PRAGMA foreign_key_check").fetchall():
        raise RuntimeError("closed backup foreign-key check failed")
    require_held_item(closed)
    source = sqlite3.connect("file:" + str(SOURCE) + "?mode=ro&immutable=1", uri=True)
    require_held_item(source)
    source_tables = table_hashes(source)
    changes = {}
    for name, digest in live_tables.items():
        if source_tables.get(name) == digest:
            continue
        quoted = '"' + name.replace('"', '""') + '"'
        before = source.execute("SELECT * FROM " + quoted).fetchall()
        after = closed.execute("SELECT * FROM " + quoted).fetchall()
        columns = [row[1] for row in closed.execute("PRAGMA table_info(" + quoted + ")")]
        changed_columns = None
        if len(before) == len(after):
            changed_columns = [column for index, column in enumerate(columns)
                               if any(a[index] != b[index] for a, b in zip(before, after))]
        changes[name] = {"before_rows": len(before), "after_rows": len(after),
                         "changed_columns_when_row_order_matches": changed_columns}
    source.close()
    closed.close()
    live.close()
    log = ROOT / "client/rpcs3/RPCS3.log"
    shutil.copy2(log, CASE / "RPCS3.closed.log")
    selected = [line for line in log.read_text(errors="replace").splitlines()
                if any(text in line for text in ("PPU Decoder:", "SPU Decoder:",
                                                "Renderer: Vulkan", "Renderer initialized on device",
                                                "Backend: Null"))]
    record = {
        "containers": states,
        "closed_db_sha256": sha(target),
        "source_db_sha256": sha(SOURCE),
        "closed_backup_all_rows_and_schema_equal": True,
        "closed_backup_byte_equality_assumed": False,
        "held_item_and_character_tuple_unchanged": True,
        "source_vs_closed_table_changes": changes,
        "runtime_log_sha256": sha(CASE / "RPCS3.closed.log"),
        "effective_runtime_log_lines": selected,
        "restoration_receipt_sha256": sha(CASE / "restoration-receipt.json"),
        "scope": "Closed unchanged source canary. No stat mutation, equip, target or damage action.",
    }
    (CASE / "closure-receipt.json").write_text(json.dumps(record, indent=2) + "\n")
    print(json.dumps(record, indent=2))


if __name__ == "__main__":
    main()
