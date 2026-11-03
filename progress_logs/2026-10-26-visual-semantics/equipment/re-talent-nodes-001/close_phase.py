"""Record held inputs and closed originals for an owned ordinary Nodes phase."""

import argparse
import hashlib
import json
from pathlib import Path
import sqlite3
import subprocess
import sys

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
sys.path.insert(0, str(ROOT / "evidence/cases/eq-selected-grenade-001/trial-001/source"))
from prepare_native_channel_trial_002 import stopped, table_hashes


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--label", required=True, choices=("A", "A-recovery001", "B", "A2"))
    args = parser.parse_args()
    stopped()
    case = ROOT / "evidence/cases/eq-talent-nodes-001" / args.label
    receipt = json.loads((case / "preparation-receipt.json").read_text())
    db = sqlite3.connect("file:" + str(case / "server.sqlite") + "?mode=ro", uri=True)
    tables = table_hashes(db)
    held = ["items", "item_talent_state", "character_equipment", "item_visual_state", "account_currencies"]
    for table in held:
        assert tables[table] == receipt["prepared_tables"][table], table
    assert json.loads(db.execute("SELECT state_json FROM item_talent_state WHERE item_id='60000019d42416a9'").fetchone()[0]) == json.loads((case / "expected-talents.json").read_text())
    backup = sqlite3.connect(case / "closed-state.sqlite")
    db.backup(backup)
    assert table_hashes(backup) == tables
    backup.close()
    db.close()
    for role in ("server", "client"):
        with (case / (role + "-docker.log")).open("x") as stream:
            subprocess.run(["docker", "logs", "--timestamps", "d1-visual-semantics-equipment-20261026-" + role],
                           stdout=stream, stderr=subprocess.STDOUT, check=True)
    trace = (case / "traces/decrypted_bap.jsonl").read_bytes()
    result = {"held_whole_tables": held, "held_prepared_talents": True,
              "all_final_tables": tables, "ordinary_changed_tables": [name for name in tables if tables[name] != receipt["prepared_tables"][name]],
              "trace_sha256": hashlib.sha256(trace).hexdigest(), "trace_bytes": len(trace),
              "closed_backup_sha256": hashlib.sha256((case / "closed-state.sqlite").read_bytes()).hexdigest(),
              "backup_rows_equal": True, "whole_DB_equality_claimed": False,
              "both_owned_containers_stopped": True, "limit": "Normal session/account/reference/counter differences are preserved. No purchase or switch input occurred."}
    with (case / "closed-state-receipt.json").open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps({key: value for key, value in result.items() if key != "all_final_tables"}, indent=2))


if __name__ == "__main__":
    main()
