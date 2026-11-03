"""Close one stopped roster comparison with native, DB and writer receipts."""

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
    parser.add_argument("--phase", choices=("A", "B", "A2"), required=True)
    parser.add_argument("--art-observation", choices=("baseline-readable", "changed-readable", "unchanged-readable", "corrupt"), required=True)
    args = parser.parse_args()
    stopped()
    case = ROOT / "evidence/cases/eq-roster-arrangement-001" / args.phase
    prep = json.loads((case / "preparation-receipt.json").read_text())
    native = json.loads((case / "native-final/receipt.json").read_text())
    assert native["phase"] == args.phase and native["native_value"] == prep["arrangement"]
    connection = sqlite3.connect("file:" + str(case / "server.sqlite") + "?mode=ro", uri=True)
    tables = table_hashes(connection)
    held = ["characters", "items", "item_talent_state", "character_equipment", "item_visual_state", "account_currencies"]
    for name in held:
        assert tables[name] == prep["prepared_tables"][name], name
    backup = sqlite3.connect(case / "closed-state.sqlite")
    connection.backup(backup)
    assert table_hashes(backup) == tables
    backup.close()
    connection.close()
    journal = (ROOT / "server/visual-probe/equipment-roster-arrangement-journal.jsonl").read_bytes()
    rows = [json.loads(line) for line in journal.splitlines()]
    case_id = "eq-roster-arrangement-001-" + args.phase.lower()
    written = [row for row in rows if row.get("case_id") == case_id and row.get("status") == "written"]
    assert len(written) == 1 and written[0]["whole_response_write_completed"] is True
    assert written[0]["item_database_commit"] is False
    (case / "writer-journal-closed.jsonl").write_bytes(journal)
    for role in ("server", "client"):
        with (case / (role + "-docker.log")).open("x") as stream:
            subprocess.run(["docker", "logs", "--timestamps", "d1-visual-semantics-equipment-20261026-" + role],
                           stdout=stream, stderr=subprocess.STDOUT, check=True)
    trace = (case / "traces/decrypted_bap.jsonl").read_bytes()
    result = {"phase": args.phase, "native_response_qualified": True,
              "visible_qualified": args.art_observation != "corrupt", "art_observation": args.art_observation,
              "intended_native_arrangement": prep["arrangement"], "native_matches_intended_value": native["native_value"] == prep["arrangement"],
              "held_whole_tables": held, "all_final_tables": tables,
              "ordinary_changed_tables": [name for name in tables if tables[name] != prep["prepared_tables"][name]],
              "whole_DB_equality_claimed": False, "backup_rows_equal": True,
              "trace_sha256": hashlib.sha256(trace).hexdigest(), "trace_bytes": len(trace),
              "closed_backup_sha256": hashlib.sha256((case / "closed-state.sqlite").read_bytes()).hexdigest(),
              "publication": written[0], "both_owned_containers_stopped": True,
              "limit": "The art observation is the supervising agent's original-image observation, not printed native-index text; native publication and committed DB are separate receipts. No character login, purchase, equip or gameplay action."}
    with (case / "closed-state-receipt.json").open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps({key: value for key, value in result.items() if key not in ("all_final_tables", "publication")}, indent=2))


if __name__ == "__main__":
    main()
