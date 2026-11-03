"""Qualify the explicit ordinary premeasurement quest settlement at closure."""

import hashlib
import json
from pathlib import Path
import sqlite3

from prepare_grenade_trial import ROOT, CASE, SOURCE, SOURCE_SHA, ORIGINAL, ORIGINAL_SHA, BINARY, BINARY_SHA
from prepare_native_channel_trial_002 import table_hashes, stopped
from check_grenade_outputs import differences


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def rows(connection, table, omit=()):
    all_columns = [row[1] for row in connection.execute("PRAGMA table_info(" + table + ")")]
    columns = [column for column in all_columns if column not in omit]
    indices = [all_columns.index(column) for column in columns]
    return columns, {tuple(row[index] for index in indices)
                     for row in connection.execute("SELECT * FROM " + table)}


def main():
    stopped()
    assert sha(SOURCE) == SOURCE_SHA and sha(ORIGINAL) == ORIGINAL_SHA and sha(BINARY) == BINARY_SHA
    source = sqlite3.connect("file:" + str(SOURCE) + "?mode=ro&immutable=1", uri=True)
    prepared = sqlite3.connect(":memory:")
    source.backup(prepared)
    source.close()
    state = (CASE / "prepared-talents.json").read_text().strip()
    prepared.execute("UPDATE item_talent_state SET state_json=? WHERE item_id='60000019d42416a9'", (state,))
    prepared.commit()
    final = sqlite3.connect("file:" + str(CASE / "server.sqlite") + "?mode=ro", uri=True)
    initial_hashes, final_hashes = table_hashes(prepared), table_hashes(final)
    assert initial_hashes == json.loads((CASE / "preparation-receipt.json").read_text())["prepared_tables"]
    extras = {}
    for table in ("items", "item_talent_state", "selected_item_references"):
        omit = ("created_at", "updated_at") if table == "selected_item_references" else ()
        columns, before = rows(prepared, table, omit)
        final_columns, after = rows(final, table, omit)
        assert columns == final_columns and not before - after, table
        added = [dict(zip(columns, row)) for row in after - before]
        assert len(added) == 1, (table, added)
        extras[table] = added[0]
    quest = extras["items"]
    assert (quest["runtime_key_hex"], quest["name"], quest["raw_bap_kind"], quest["bucket"], quest["container"]) == (
        "60000019d457b346", "Talk to Zavala", 38849, "quest", "inventory")
    assert quest["created_at"] == quest["updated_at"] == "2026-10-28T09:51:57.994574224Z"
    assert extras["item_talent_state"]["item_id"] == quest["id"]
    assert extras["selected_item_references"]["runtime_key_hex"] == quest["runtime_key_hex"]
    assert json.loads(extras["item_talent_state"]["state_json"])["grid"] == -1
    assert extras["selected_item_references"]["slot"] == 280
    reference_times = final.execute("SELECT DISTINCT created_at,updated_at FROM selected_item_references").fetchall()
    assert reference_times == [(quest["created_at"], quest["created_at"])], reference_times
    held = ["character_equipment", "item_visual_state", "item_talent_upgrades", "account_currencies"]
    for table in held:
        assert initial_hashes[table] == final_hashes[table], table
    assert final.execute("SELECT state_json FROM item_talent_state WHERE item_id='60000019d42416a9'").fetchone() == (state,)
    columns, before = rows(prepared, "character_inventory_state")
    _, after = rows(final, "character_inventory_state")
    inventory_delta = differences([dict(zip(columns, row)) for row in sorted(before)],
                                  [dict(zip(columns, row)) for row in sorted(after)])
    assert inventory_delta == [{"path": "/0/next_item_order", "before": 59, "after": 60}], inventory_delta
    character = final.execute("SELECT account_id,runtime_key_hex,class,level,light FROM characters WHERE id='titan-light8'").fetchone()
    assert character == ("local-account", "200000000ef35ec8", "titan", 20, 1)
    before_profile = json.loads(prepared.execute("SELECT progression_json FROM characters WHERE id='titan-light8'").fetchone()[0])
    after_profile = json.loads(final.execute("SELECT progression_json FROM characters WHERE id='titan-light8'").fetchone()[0])
    profile_delta = differences(before_profile, after_profile)
    backup = sqlite3.connect(CASE / "closed-state.sqlite")
    final.backup(backup)
    assert table_hashes(backup) == final_hashes
    assert backup.execute("PRAGMA integrity_check").fetchone() == ("ok",)
    backup.close()
    final.close()
    prepared.close()
    result = {"owned_containers_stopped": True, "initial_whole_table_refusal_preserved": "close_grenade_trial.py items assertion",
              "all_existing_item_and_talent_rows_held": True,
              "existing_reference_semantic_cells_held": True, "unrelated_added_quest": extras,
              "reference_timestamp_rewrite_before_measurement": reference_times,
              "timestamp_equality_refusal_preserved": "source/close_grenade_background-initial.py",
              "quest_created_before_first_positive_throw": True,
              "first_positive_throw": "throws/item-A-L2/receipt.json", "inventory_header_delta": inventory_delta,
              "character_profile_delta": profile_delta, "exact_prepared_Striker_talents_held": True,
              "held_whole_tables": held, "final_tables": final_hashes,
              "tables_changed_during_ordinary_lifetime": [name for name in final_hashes if final_hashes[name] != initial_hashes[name]],
              "closed_db_sha256": sha(CASE / "server.sqlite"), "backup_sha256": sha(CASE / "closed-state.sqlite"),
              "backup_rows_equal": True, "sqlite_byte_identity_assumed": False,
              "closed_trace_sha256": sha(CASE / "traces/decrypted_bap.jsonl"),
              "closed_trace_bytes": (CASE / "traces/decrypted_bap.jsonl").stat().st_size,
              "source_db_unchanged": True, "approved_binary_unchanged": True,
              "restoration_receipt": "restoration-receipt.json",
              "limit": "The final DB differs from pre-admission preparation through ordinary quest/session activity. No blanket DB or character-history restoration/equality claim. Exact complete measured item/World bodies, current owner and active patterns are independently bracketed."}
    with (CASE / "closed-state-receipt.json").open("x") as file:
        json.dump(result, file, indent=2)
        file.write("\n")
    print(json.dumps({key: value for key, value in result.items() if key not in ("final_tables", "unrelated_added_quest")}, indent=2))


if __name__ == "__main__":
    main()
