"""Back up the stopped source without preparing any item or progression cells."""
import hashlib
import json
from pathlib import Path
import sqlite3
import sys

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
sys.path.insert(0, str(ROOT))
from prepare_roster_light_trial import stopped, table_hashes

SOURCE = ROOT / "evidence/cases/eq-character-progression-values-001/qualification-001/final.sqlite"
CASE = ROOT / "evidence/cases/eq-character-progression-values-001/trial-001"
EXPECTED = "e72b795c8b17cdea795b6cd22b436a56b3b80adeb1c49c6f414ccf39e250cca5"

def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()

def main():
    stopped()
    assert sha(SOURCE) == EXPECTED
    source = sqlite3.connect("file:" + str(SOURCE) + "?mode=ro&immutable=1", uri=True)
    source.row_factory = sqlite3.Row
    assert source.execute("PRAGMA integrity_check").fetchone()[0] == "ok"
    rows = table_hashes(source)
    schema = source.execute("SELECT type,name,tbl_name,sql FROM sqlite_master ORDER BY type,name,tbl_name").fetchall()
    character = dict(source.execute("SELECT * FROM characters WHERE id='titan-light8'").fetchone())
    profile = json.loads(character["progression_json"])
    assert character["account_id"] == "local-account" and character["runtime_key_hex"] == "200000000ef35ec8"
    assert character["level"] == 20 and character["light"] == 1 and len(profile["initial_progressions"]) == 37
    assert profile["initial_progressions"][13] == [0, 0, 0]
    assert not source.execute("SELECT * FROM reward_progressions WHERE character_id='titan-light8' AND slot=13").fetchall()
    CASE.mkdir(parents=True, exist_ok=False)
    (CASE / "client").mkdir()
    target = sqlite3.connect(CASE / "server.sqlite")
    source.backup(target)
    assert table_hashes(target) == rows
    assert [tuple(row) for row in target.execute("SELECT type,name,tbl_name,sql FROM sqlite_master ORDER BY type,name,tbl_name")] == [tuple(row) for row in schema]
    assert target.execute("PRAGMA integrity_check").fetchone()[0] == "ok" and not target.execute("PRAGMA foreign_key_check").fetchall()
    target.close(); source.close()
    assert sha(SOURCE) == EXPECTED
    receipt = {"source_db": str(SOURCE), "source_db_sha256": EXPECTED, "prepared_db_sha256": sha(CASE / "server.sqlite"), "all_table_hashes": rows,
               "schema_and_rows_equal": True, "character": character, "source_values13": [0, 0, 0], "initial_progression_count": 37,
               "sole_semantic_change": "None; consistent disposable backup only. No grant, item/talent/history/XP/reference mutation before baseline.", "runtime_started": False}
    (CASE / "fixture-preparation001.json").write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps({"case": str(CASE), "prepared_db_sha256": receipt["prepared_db_sha256"], "all_rows_and_schema_held": True, "runtime_started": False}))

if __name__ == "__main__":
    main()
