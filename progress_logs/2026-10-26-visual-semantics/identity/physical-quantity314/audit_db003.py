#!/usr/bin/env python3
"""Read-only closed-DB comparison; private auth and lifetime values stay private."""
import argparse
from collections import Counter
import hashlib
import json
from pathlib import Path
import sqlite3


def digest(data):
    return hashlib.sha256(data).hexdigest()


def tables(connection):
    return {row[0] for row in connection.execute(
        "SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'")}


def columns(connection, table):
    return [row[1] for row in connection.execute(f'PRAGMA table_info("{table}")')]


def rows(connection, table):
    return Counter(tuple(row) for row in connection.execute(f'SELECT * FROM "{table}"'))


def changes(before, after):
    a, b = tables(before), tables(after)
    result = []
    for table in sorted(a & b):
        assert columns(before, table) == columns(after, table)
        old, new = rows(before, table), rows(after, table)
        if old != new:
            result.append(dict(table=table, before=sum(old.values()), after=sum(new.values()),
                               removed=sum((old - new).values()), added=sum((new - old).values())))
    assert not a - b
    return dict(changed_tables=result,
                added_tables={table: sum(rows(after, table).values()) for table in sorted(b - a)})


def quest(connection):
    key, cid = "6f53ca7150de903c", "generated-destination:titan-light8"
    row = connection.execute("SELECT character_id,values_json,revision,definition_json "
                             "FROM quest_progress WHERE runtime_key_hex=?", (key,)).fetchone()
    assert row[0] == cid
    definition = json.loads(row[3])
    return dict(key=key, character_id=row[0], values=json.loads(row[1]), revision=row[2],
                definition_sha256=digest(row[3].encode()),
                definition=definition)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    paths = dict(donor=args.root / "input/native4-earned-four.sqlite",
                 ready=args.root / "output001/ready-runtime.sqlite",
                 oracle=args.root / "output001/oracle.sqlite")
    connections = {name: sqlite3.connect(f"file:{path}?mode=ro", uri=True)
                   for name, path in paths.items()}
    checks = {}
    for name, connection in connections.items():
        assert connection.execute("PRAGMA integrity_check").fetchall() == [("ok",)]
        assert not connection.execute("PRAGMA foreign_key_check").fetchall()
        checks[name] = dict(path=str(paths[name]), bytes=paths[name].stat().st_size,
                            sha256=digest(paths[name].read_bytes()), integrity="ok", foreign_key_errors=0)
    assert checks["donor"]["sha256"] == "5ced4bb7b19a06a1fe44bf5e71906d9c45b09dacea136572f0ef440554fe3f46"
    donor, ready, oracle = (connections[name] for name in ("donor", "ready", "oracle"))
    initial = changes(donor, ready)
    assert initial == dict(changed_tables=[
        dict(table="character_equipment", before=10, after=55, removed=0, added=45),
        dict(table="quest_fact_receipts", before=2, after=4, removed=0, added=2),
        dict(table="schema_migrations", before=19, after=22, removed=0, added=3)],
        added_tables=dict(game_participants=0))

    # Modern migration21 indexes existing, unambiguous equipped items. No item
    # is granted, moved or altered, and every pre-existing equipment row remains.
    added_equipment = rows(ready, "character_equipment") - rows(donor, "character_equipment")
    for character, bucket, item, created, updated in added_equipment.elements():
        assert ready.execute("SELECT count(*) FROM items WHERE character_id=? AND bucket=? "
                             "AND id=? AND container='equipped' AND updated_at=?",
                             (character, bucket, item, updated)).fetchone()[0] == 1
        assert created == updated
        assert ready.execute("SELECT count(*) FROM items WHERE character_id=? AND bucket=? "
                             "AND container='equipped'", (character, bucket)).fetchone()[0] == 1

    # Migration22 aliases the exact historical combat receipt under the new
    # occurrence identity without consulting today's quantity1 policy.
    added_facts = rows(ready, "quest_fact_receipts") - rows(donor, "quest_fact_receipts")
    for character, event, request, receipt in added_facts.elements():
        assert event.startswith("native-combat-occurrence/")
        assert donor.execute("SELECT count(*) FROM quest_fact_receipts WHERE character_id=? "
                             "AND event_id LIKE 'native-combat/%' AND request_json=? AND receipt_json=?",
                             (character, request, receipt)).fetchone()[0] == 1
    original_quest, ready_quest, final_quest = (quest(c) for c in (donor, ready, oracle))
    assert original_quest == ready_quest
    assert ready_quest["values"] == [4, 0, 0, 0, 0, 0, 0, 0] and ready_quest["revision"] == 2
    assert final_quest["values"] == [5, 0, 0, 0, 0, 0, 0, 0] and final_quest["revision"] == 3
    assert final_quest["definition_sha256"] == original_quest["definition_sha256"]
    for name in ("definition",):
        del original_quest[name], ready_quest[name], final_quest[name]

    expected_final = {"game_event_receipts", "game_events", "game_instances", "quest_fact_receipts",
                      "quest_loot_allocations", "quest_loot_counters", "quest_loot_pickups",
                      "quest_progress", "quest_progress_events"}
    final = changes(ready, oracle)
    assert not final["added_tables"]
    assert {row["table"] for row in final["changed_tables"]} == expected_final
    for table in ("accounts", "characters", "items", "selected_item_references", "character_equipment"):
        if table != "character_equipment":
            assert rows(donor, table) == rows(ready, table)
        assert rows(ready, table) == rows(oracle, table)
    assert not (rows(donor, "quest_loot_allocations") - rows(oracle, "quest_loot_allocations"))
    assert not (rows(donor, "quest_loot_pickups") - rows(oracle, "quest_loot_pickups"))
    assert ready.execute("SELECT count(*) FROM quest_loot_allocations").fetchone()[0] == 2
    assert oracle.execute("SELECT count(*) FROM quest_loot_allocations").fetchone()[0] == 3
    binding, pickup = oracle.execute("SELECT binding_json,pickup_json FROM quest_loot_allocations "
                                     "WHERE character_id=? AND allocation_id=3",
                                     ("generated-destination:titan-light8",)).fetchone()
    bound = json.loads(binding)
    assert bound["allocation"]["quantity"] == 1
    assert bound["quest_key"] == "6f53ca7150de903c"
    assert bound["policy_id"] == "scattered-pack-shiplinks-vandal"
    assert bound["policy_version"] == "ps3-1.24-quest-progression-v1"
    assert pickup
    result = dict(id="physical-quantity314-closed-db-audit003", offline_only=True,
                  databases=checks, donor_to_ready=initial, ready_to_oracle=final,
                  initial_quest=ready_quest, oracle_final_quest=final_quest,
                  fresh_binding=dict(quantity=1, quest_key=bound["quest_key"], policy_id=bound["policy_id"],
                                     policy_version=bound["policy_version"],
                                     sha256=digest(binding.encode()), pickup_receipt_present=True),
                  migration_disclosure=["20: new empty game_participants table.",
                                        "21:45 slot rows index already equipped, unambiguous existing items; no inventory grant or move.",
                                        "22:two occurrence aliases copy historical native-combat requests and decisions exactly; old rows retained."],
                  invariants=["All original account/character/item/reference rows and earned quest4/revision2 held in runtime-ready DB.",
                              "Old allocation/pickup rows retained. New allocation3 exists only in disposable offline oracle; ready fixture counter remains pre-death.",
                              "No auth/provider/IP rewrite, fixture grant, counter edit, gameplay replay or native run occurred."])
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(output_sha256=digest(args.output.read_bytes()), ready_sha256=checks["ready"]["sha256"],
                          oracle_sha256=checks["oracle"]["sha256"], initial_credit=4, final_credit=5)))
    for connection in connections.values():
        connection.close()


if __name__ == "__main__":
    main()
