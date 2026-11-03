"""Preserve the closed owned trial and check all held inventory inputs."""

import hashlib
import json
from pathlib import Path
import shutil
import sqlite3
import subprocess

from prepare_grenade_trial import ROOT, CASE, SOURCE, SOURCE_SHA, ORIGINAL, ORIGINAL_SHA, BINARY, BINARY_SHA
from prepare_native_channel_trial_002 import table_hashes, stopped


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    stopped()
    for path, expected in ((SOURCE, SOURCE_SHA), (ORIGINAL, ORIGINAL_SHA), (BINARY, BINARY_SHA)):
        assert sha(path) == expected, str(path)
    logs = CASE / "closed-logs"
    logs.mkdir(exist_ok=False)
    for name in ("server", "client"):
        with (logs / (name + "-docker.log")).open("x") as file:
            subprocess.run(["docker", "logs", "--timestamps", "d1-visual-semantics-equipment-20261026-" + name],
                           stdout=file, stderr=subprocess.STDOUT, check=True)
    shutil.copy2(ROOT / "client/rpcs3/RPCS3.log", logs / "RPCS3.log")
    preparation = json.loads((CASE / "preparation-receipt.json").read_text())
    database = sqlite3.connect("file:" + str(CASE / "server.sqlite") + "?mode=ro", uri=True)
    database.execute("BEGIN")
    tables = table_hashes(database)
    held = ["items", "item_talent_state", "item_visual_state", "character_equipment",
            "selected_item_references", "character_inventory_state", "item_talent_upgrades"]
    for name in held:
        assert tables[name] == preparation["prepared_tables"][name], name
    talents = json.loads(database.execute("SELECT state_json FROM item_talent_state WHERE item_id='60000019d42416a9'").fetchone()[0])
    assert talents == json.loads((CASE / "prepared-talents.json").read_text())
    character = database.execute("SELECT account_id,runtime_key_hex,class,level,light FROM characters WHERE id='titan-light8'").fetchone()
    assert character == ("local-account", "200000000ef35ec8", "titan", 20, 1), character
    database.commit()
    backup = sqlite3.connect(CASE / "closed-state.sqlite")
    database.backup(backup)
    assert table_hashes(backup) == tables
    assert backup.execute("PRAGMA integrity_check").fetchone() == ("ok",)
    backup.close()
    database.close()
    result = {"owned_containers_stopped": True, "held_inventory_tables": held,
              "held_tables_match_prepared_baseline": True, "exact_prepared_talents_held": True,
              "character_identity_and_level_held": True, "final_tables": tables,
              "tables_changed_during_ordinary_lifetime": [name for name in tables if tables[name] != preparation["prepared_tables"][name]],
              "closed_db_sha256": sha(CASE / "server.sqlite"), "backup_sha256": sha(CASE / "closed-state.sqlite"),
              "backup_rows_equal": True, "sqlite_byte_identity_assumed": False,
              "closed_trace_sha256": sha(CASE / "traces/decrypted_bap.jsonl"),
              "closed_trace_bytes": (CASE / "traces/decrypted_bap.jsonl").stat().st_size,
              "source_db_unchanged": True, "approved_binary_unchanged": True,
              "scope": "Owned runtime closure and held-input proof. Global launcher/config restoration follows as a separate receipt."}
    with (CASE / "closed-state-receipt.json").open("x") as file:
        json.dump(result, file, indent=2)
        file.write("\n")
    print(json.dumps({key: value for key, value in result.items() if key != "final_tables"}, indent=2))


if __name__ == "__main__":
    main()
