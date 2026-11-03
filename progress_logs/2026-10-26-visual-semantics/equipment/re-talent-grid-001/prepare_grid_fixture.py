"""Prepare only the shared-node baseline in an owned stopped disposable DB."""

import copy
import hashlib
import json
from pathlib import Path
import sqlite3
import sys

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
sys.path.insert(0, str(ROOT))
from prepare_roster_light_trial import stopped, table_hashes

SOURCE = ROOT / "evidence/cases/eq-zavala-vendor-readback-001/trial-001/final.sqlite"
EXPECTED_SOURCE = "f1fb18fd28983b19c4a6a58c2325521bee8893a06ff55c594951c9667e0b0bad"
CASE = ROOT / "evidence/cases/eq-talent-grid-001/trial-001"
KEY = "60000019d457b339"


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    stopped()
    assert sha(SOURCE) == EXPECTED_SOURCE
    source = sqlite3.connect("file:" + str(SOURCE) + "?mode=ro&immutable=1", uri=True)
    source.row_factory = sqlite3.Row
    assert source.execute("PRAGMA integrity_check").fetchone()[0] == "ok"
    item = dict(source.execute("SELECT * FROM items WHERE runtime_key_hex=?", (KEY,)).fetchone())
    assert (item["owner_account_id"], item["character_id"], item["raw_bap_kind"], item["public_hash"], item["container"]) == (
        "local-account", "titan-light8", 34861, 1265320643, "backpack")
    before_row = dict(source.execute("SELECT * FROM item_talent_state WHERE item_id=?", (item["id"],)).fetchone())
    before_state = json.loads(before_row["state_json"])
    assert before_state["grid"] == 338 and before_state["progression"] == 232
    assert before_state["xp"] == [0, 0, 0] and before_state["nodes"][3] == 0
    assert before_state["nodes"][0] == before_state["nodes"][6] == 1
    next_state = copy.deepcopy(before_state)
    next_state["nodes"][6] = 0
    restored = copy.deepcopy(next_state)
    restored["nodes"][6] = 1
    assert restored == before_state
    next_json = json.dumps(next_state, separators=(",", ":"))
    before_tables = table_hashes(source)
    CASE.mkdir(parents=True, exist_ok=False)
    (CASE / "client").mkdir()
    database = sqlite3.connect(CASE / "server.sqlite")
    source.backup(database)
    assert table_hashes(database) == before_tables
    database.execute("BEGIN IMMEDIATE")
    result = database.execute("UPDATE item_talent_state SET state_json=? WHERE item_id=? AND state_json=?",
                              (next_json, item["id"], before_row["state_json"]))
    assert result.rowcount == 1
    database.commit()
    assert database.execute("PRAGMA integrity_check").fetchone()[0] == "ok"
    assert not database.execute("PRAGMA foreign_key_check").fetchall()
    after_tables = table_hashes(database)
    assert [name for name in before_tables if before_tables[name] != after_tables[name]] == ["item_talent_state"]
    after_row = dict(zip([row[1] for row in database.execute("PRAGMA table_info(item_talent_state)")],
                        database.execute("SELECT * FROM item_talent_state WHERE item_id=?", (item["id"],)).fetchone()))
    assert {key: value for key, value in before_row.items() if key != "state_json"} == {
        key: value for key, value in after_row.items() if key != "state_json"}
    database.close()
    source.close()
    assert sha(SOURCE) == EXPECTED_SOURCE
    receipt = {"status": "Stopped disposable baseline only; no launcher/config change or runtime start.",
               "source_db": str(SOURCE), "source_db_sha256": EXPECTED_SOURCE,
               "prepared_db_sha256": sha(CASE / "server.sqlite"), "item": item,
               "before_talent_row": before_row, "after_talent_row": after_row,
               "before_tables": before_tables, "after_tables": after_tables,
               "sole_semantic_change": "Owned Unwilling Nodes[6]1→0 before baseline; only shared node0 remains active. XP[0] stays0 and all other state and rows hold.",
               "limit": "Diagnostic shared-node fixture, held across all measured phases. No XP preparation, grant, upgrade, purchase, equip or grid-selector DB write."}
    (CASE / "fixture-preparation001.json").write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps({"case": str(CASE), "prepared_db_sha256": receipt["prepared_db_sha256"],
                      "source_held": True, "changed_table": "item_talent_state", "runtime_started": False}))


if __name__ == "__main__":
    main()
