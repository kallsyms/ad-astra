"""One stopped, disposable history-71 prerequisite; no encounter/target writes.

Reuses the accepted shader/discovery helper's exact progression JSON CAS and
canonical unlock_flags legacy representation. The original native_history byte
string remains unchanged. This helper never launches or publishes anything.
"""

import base64
import copy
import hashlib
import json
from pathlib import Path
import re
import sqlite3

from prepare_native_channel_trial_002 import ROOT, stopped, table_hashes
from prepare_read_only_stat_provider import SOURCE, SOURCE_SHA, require_held_item, schema_rows


OUTPUT = ROOT / "evidence/attack-lair-baseline-002"


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    stopped()
    if OUTPUT.exists() or sha(SOURCE) != SOURCE_SHA:
        raise RuntimeError("fresh destination and exact closed original required")
    catalog = ROOT / "attack-source/v2/internal/investment/unlock_flags_generated.go"
    if sha(catalog) != "8e2639ddd213b6c8ed7d5d903463fe46235dad20f8a24eef4ff6d60a0359178c":
        raise RuntimeError("frozen source/runtime mapping differs")
    rows = re.findall(r"\{PublicHash: (0x[0-9a-f]+), RuntimeID: (0x[0-9a-f]+)\}",
                      catalog.read_text())
    if rows[71] != ("0x8b589f41", "0x00ba"):
        raise RuntimeError("history-71 mapping differs")
    source = sqlite3.connect("file:" + str(SOURCE) + "?mode=ro&immutable=1", uri=True)
    require_held_item(source)
    before_tables, before_schema = table_hashes(source), schema_rows(source)
    original_row = source.execute("SELECT * FROM characters WHERE id=?", ("titan-light8",)).fetchone()
    columns = [row[1] for row in source.execute("PRAGMA table_info(characters)")]
    index = columns.index("progression_json")
    raw = original_row[index]
    profile = json.loads(raw)
    history = profile["native_history"]
    history = list(base64.b64decode(history, validate=True)) if isinstance(history, str) else history
    if len(history) != 2048 or history[71] != 1 or "71" in profile.get("unlock_flags", {}):
        raise RuntimeError("require the exact known-false source with no existing override")
    after = copy.deepcopy(profile)
    after.setdefault("unlock_flags", {})["71"] = 7
    if {key: value for key, value in after.items() if key != "unlock_flags"} != {
            key: value for key, value in profile.items() if key != "unlock_flags"}:
        raise RuntimeError("unexpected profile field change")
    next_raw = json.dumps(after, separators=(",", ":"))
    OUTPUT.mkdir()
    destination = sqlite3.connect(OUTPUT / "server.sqlite", isolation_level=None)
    source.backup(destination)
    if table_hashes(destination) != before_tables or schema_rows(destination) != before_schema:
        raise RuntimeError("backup changed source rows/schema")
    destination.execute("BEGIN IMMEDIATE")
    try:
        changed = destination.execute(
            "UPDATE characters SET progression_json=? WHERE id=? AND progression_json=?",
            (next_raw, "titan-light8", raw)).rowcount
        if changed != 1:
            raise RuntimeError("exact progression compare-and-set failed")
        require_held_item(destination)
        after_row = destination.execute("SELECT * FROM characters WHERE id=?", ("titan-light8",)).fetchone()
        if any(a != b for i, (a, b) in enumerate(zip(original_row, after_row)) if i != index):
            raise RuntimeError("unrelated character cell changed")
        changed_tables = [name for name, value in table_hashes(destination).items()
                          if value != before_tables[name]]
        if changed_tables != ["characters"]:
            raise RuntimeError("unrelated table changed")
        if destination.execute("PRAGMA integrity_check").fetchone() != ("ok",):
            raise RuntimeError("prepared baseline integrity failed")
        if destination.execute("PRAGMA foreign_key_check").fetchall():
            raise RuntimeError("prepared baseline foreign keys failed")
        destination.commit()
    except BaseException:
        destination.rollback()
        raise
    destination.close()
    source.close()
    if sha(SOURCE) != SOURCE_SHA:
        raise RuntimeError("immutable original changed")
    for name, value in (("before-progression.json", raw), ("after-progression.json", next_raw)):
        (OUTPUT / name).write_text(value)
    receipt = dict(
        status="Committed disposable baseline only; no native publication or earning claim.",
        source_db_sha256=SOURCE_SHA, baseline_db_sha256=sha(OUTPUT / "server.sqlite"),
        character="titan-light8", runtime_key="200000000ef35ec8",
        sole_semantic_delta={"path": "/unlock_flags/71", "before": None, "after": 7,
                             "effective_native_history_before": 1, "effective_native_history_after": 3},
        original_native_history_bytes_held=True, other_character_cells_held=True,
        all_other_tables_held=True, backup_rows_and_schema_equal=True,
        before_json_sha256=hashlib.sha256(raw.encode()).hexdigest(),
        after_json_sha256=hashlib.sha256(next_raw.encode()).hexdigest(),
        producer="Canonical legacy value 7 >> 1 = native HistoryTrue 3; StoredCharacterHistory.",
        source="Director group 80a5e244/881eb920 state 4 reads runtime 00ba, "
               "mapped to character history slot 71/public 8b589f41.",
        limits="Unearned Director-availability preparation, held across all measured legs. "
               "No quest ownership, unmapped 2551, encounter, kills, targets, rewards, "
               "item, talent, equipment, saved PowerLevel or World-stat input mutation.",
    )
    (OUTPUT / "receipt.json").write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps(receipt, indent=2))


if __name__ == "__main__":
    main()
