#!/usr/bin/env python3
"""Update only three now-declared selectors in two historical quest snapshots."""

import hashlib
import json
from pathlib import Path
import sqlite3


ROOT = Path("/tmp/d1-f37-walker111")


def sha(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def rows(db, table):
    return sorted(db.execute('SELECT * FROM "' + table + '"').fetchall(), key=repr)


def main():
    source = ROOT / "prefield-source065.sqlite"
    output = ROOT / "metadata065.sqlite"
    assert not output.exists()
    catalog_path = ROOT / "source020/v2/internal/investment/quest_objectives.json"
    catalog = {q["raw_kind"]: q for q in json.loads(catalog_path.read_text())["quests"]}
    original = sqlite3.connect(source.as_uri() + "?mode=ro", uri=True)
    corrected = sqlite3.connect(output)
    changes = []
    try:
        original.backup(corrected)
        for key, raw in original.execute("SELECT runtime_key_hex,definition_json FROM quest_progress WHERE character_id='titan-light8'"):
            old = json.loads(raw)
            current = catalog[old["raw_kind"]]
            normalized = json.loads(json.dumps(old))
            for objective in normalized["objectives"]:
                objective.setdefault("selector", 0)
            if normalized == current:
                continue
            assert old["raw_kind"] in (38712, 38850)
            left, right = json.loads(json.dumps(normalized)), json.loads(json.dumps(current))
            for a, b in zip(left["objectives"], right["objectives"]):
                assert a.pop("selector") == 0
                assert b.pop("selector") in (447, 448, 595)
            assert left == right, "not a compatible selector-only definition"
            encoded = json.dumps(current, separators=(",", ":"))
            assert corrected.execute("UPDATE quest_progress SET definition_json=? WHERE runtime_key_hex=? AND definition_json=?",
                                     (encoded, key, raw)).rowcount == 1
            changes.append(dict(runtime_key=key, old=old, current=current))
        assert len(changes) == 2
        corrected.commit()
        assert corrected.execute("PRAGMA integrity_check").fetchone()[0] == "ok"
        assert not corrected.execute("PRAGMA foreign_key_check").fetchall()
        for table, in original.execute("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'"):
            before, after = rows(original, table), rows(corrected, table)
            if table == "quest_progress":
                columns = [r[1] for r in original.execute("PRAGMA table_info(quest_progress)")]
                index = columns.index("definition_json")
                before = sorted([r[:index] + r[index + 1:] for r in before], key=repr)
                after = sorted([r[:index] + r[index + 1:] for r in after], key=repr)
            assert before == after, table
    finally:
        corrected.close()
        original.close()
    result = dict(id="F37-compatible-quest-metadata065", source_sha256=sha(source), output_sha256=sha(output),
                  current_catalog_sha256=sha(catalog_path), changes=changes,
                  all_other_cells_held=True, counters_revisions_receipts_rewards_items_mission_held=True,
                  no_live_DB_modified=True)
    (ROOT / "metadata065.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({k: result[k] for k in ("id", "source_sha256", "output_sha256", "all_other_cells_held")}))


if __name__ == "__main__":
    main()
