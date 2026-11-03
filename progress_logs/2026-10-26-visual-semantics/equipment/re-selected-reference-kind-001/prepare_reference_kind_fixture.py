"""Back up the stopped source without preparing any item or progression cells."""
import hashlib
import json
from pathlib import Path
import sqlite3
import sys

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
sys.path.insert(0, str(ROOT))
from prepare_roster_light_trial import stopped, table_hashes

SOURCE = ROOT / "evidence/cases/eq-zavala-vendor-readback-001/trial-001/final.sqlite"
CASE = ROOT / "evidence/cases/eq-selected-reference-kind-001/trial-001"
EXPECTED = "f1fb18fd28983b19c4a6a58c2325521bee8893a06ff55c594951c9667e0b0bad"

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
    item = dict(source.execute("SELECT * FROM items WHERE runtime_key_hex='60000019d4579372'").fetchone())
    talents = dict(source.execute("SELECT * FROM item_talent_state WHERE item_id=?", (item["id"],)).fetchone())
    reference = dict(source.execute("SELECT * FROM selected_item_references WHERE runtime_key_hex=?", (item["runtime_key_hex"],)).fetchone())
    state = json.loads(talents["state_json"])
    assert item["owner_account_id"] == "local-account" and item["character_id"] == "titan-light8" and item["container"] == "backpack"
    assert item["raw_bap_kind"] == reference["raw_bap_kind"] == 36366 and reference["slot"] == 93 and reference["meta0"] == 1
    assert state["grid"] == 279 and state["progression"] == -1 and state["xp"] == [0, 0, 0] and state["nodes"] == [1] + [0]*35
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
               "schema_and_rows_equal": True, "item": item, "before_talent_row": talents, "after_talent_row": talents, "reference": reference,
               "sole_semantic_change": "None; consistent disposable backup only. No grant, item/talent/history/XP/reference mutation before baseline.", "runtime_started": False}
    (CASE / "fixture-preparation001.json").write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps({"case": str(CASE), "prepared_db_sha256": receipt["prepared_db_sha256"], "all_rows_and_schema_held": True, "runtime_started": False}))

if __name__ == "__main__":
    main()
