"""Read the closed disposable DB and compare it with the immutable earned donor."""
import base64
import hashlib
import json
from pathlib import Path
import sqlite3

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/identity/item-equipped121")


def read_db(path):
    connection = sqlite3.connect(f"file:{path}?mode=ro", uri=True)
    connection.row_factory = sqlite3.Row
    assert connection.execute("PRAGMA integrity_check").fetchone()[0] == "ok"
    assert not connection.execute("PRAGMA foreign_key_check").fetchall()
    return connection


def row(connection, query, parameters=()):
    return dict(connection.execute(query, parameters).fetchone())


def main():
    donor = ROOT / "private/earned235-final.sqlite"
    final = ROOT / "server/server121.sqlite"
    original_hash = hashlib.sha256(donor.read_bytes()).hexdigest()
    assert original_hash == "4ff599cc89ec02bce2368c830305fd29a8c39a8c4b7fd87e19f62a549dfd467a"
    before, after = read_db(donor), read_db(final)
    changes = []
    tables = [r[0] for r in before.execute("SELECT name FROM sqlite_master WHERE type='table' ORDER BY name")]
    for table in tables:
        # Table names come exclusively from this immutable donor's SQLite catalog.
        left = set(map(tuple, before.execute(f'SELECT * FROM "{table}"')))
        right = set(map(tuple, after.execute(f'SELECT * FROM "{table}"')))
        if left != right:
            changes.append({"table": table, "before_rows": len(left), "after_rows": len(right),
                            "removed_or_replaced": len(left - right), "added_or_replaced": len(right - left)})
    character_query = "SELECT * FROM characters WHERE id='titan-light8'"
    initial_character, final_character = row(before, character_query), row(after, character_query)
    assert final_character["runtime_key_hex"] == "200000000ef35ec8"
    assert final_character["account_id"] == "local-account"
    assert final_character["class"] == "titan" and final_character["level"] == 20 and final_character["light"] == 1
    initial_profile = json.loads(initial_character["progression_json"])
    final_profile = json.loads(final_character["progression_json"])
    profile_delta = [k for k in initial_profile if initial_profile[k] != final_profile[k]]
    assert profile_delta == ["native_values"]
    native_delta = [[i, x, y] for i, (x, y) in enumerate(zip(initial_profile["native_values"], final_profile["native_values"])) if x != y]
    assert native_delta == [[32, 600, 700]]
    history = base64.b64decode(final_profile["native_history"], validate=True)
    assert len(history) == 2048 and history[615] == 3
    assert final_profile["unlock_flags"].get("615") is None
    claims_query = "SELECT * FROM quest_reward_claims ORDER BY character_id,step_hash"
    initial_claims = [dict(r) for r in before.execute(claims_query)]
    final_claims = [dict(r) for r in after.execute(claims_query)]
    assert all(r in final_claims for r in initial_claims)
    added = [r for r in final_claims if r not in initial_claims]
    assert len(added) == 1 and added[0]["step_hash"] == 2804855770
    claim = json.loads(added[0]["receipt_json"])
    assert claim["runtime_key_hex"] == "6001e90000000003"
    assert claim["successor_key"] == "6001e90000000004"
    assert claim["retired_keys"] == ["6001e90000000003"]
    assert claim["completed_progress"]["values"] == [1, 0, 0, 0, 0, 0, 0, 0]
    item_query = "SELECT runtime_key_hex,public_hash,raw_bap_kind,name,bucket,container,power_level FROM items WHERE runtime_key_hex IN ('60000019d4484597','6001e90000000002','6001e90000000003','6001e90000000004') ORDER BY runtime_key_hex"
    items = [dict(r) for r in after.execute(item_query)]
    by_key = {r["runtime_key_hex"]: r for r in items}
    assert by_key["6001e90000000002"]["container"] == "equipped"
    assert by_key["60000019d4484597"]["container"] == "backpack"
    assert "6001e90000000003" not in by_key
    assert by_key["6001e90000000004"]["raw_bap_kind"] == 0x975B
    assert by_key["6001e90000000004"]["public_hash"] == 386582621
    quest_query = "SELECT * FROM quest_progress ORDER BY runtime_key_hex"
    initial_quests = [dict(r) for r in before.execute(quest_query)]
    final_quests = [dict(r) for r in after.execute(quest_query)]
    held_quest = next(r for r in initial_quests if r["runtime_key_hex"] == "60000019d457b348")
    assert held_quest in final_quests
    successor = next(r for r in final_quests if r["runtime_key_hex"] == "6001e90000000004")
    assert json.loads(successor["values_json"]) == [0] * 8 and successor["revision"] == 1
    equipment_query = "SELECT bucket,item_id FROM character_equipment ORDER BY bucket"
    left_equipment = dict(before.execute(equipment_query))
    right_equipment = dict(after.execute(equipment_query))
    assert [k for k in left_equipment if left_equipment[k] != right_equipment[k]] == ["primary"]
    account_query = "SELECT * FROM accounts WHERE id='local-account'"
    initial_account, final_account = row(before, account_query), row(after, account_query)
    account_delta = [k for k in initial_account if initial_account[k] != final_account[k]]
    assert final_account["parent_key_hex"] == "4000000007bad13f"
    assert final_account["selected_character_id"] == "titan-light8"
    assert before.execute("SELECT count(*) FROM rpcn_identities").fetchone()[0] == 0
    assert after.execute("SELECT count(*) FROM rpcn_identities").fetchone()[0] == 0
    output = {"status": "closed_DB_independently_qualified", "donor_sha256": original_hash,
              "final_DB_sha256": hashlib.sha256(final.read_bytes()).hexdigest(),
              "integrity_and_foreign_keys": "PASS for donor and final", "table_count": len(tables),
              "table_differences": changes, "items": items, "claim": claim,
              "unchanged_prior_claims": len(initial_claims), "new_claims": len(added),
              "final_quests": final_quests, "other_quest_exactly_held": True,
              "other_15_equipment_assignments_held": True, "native_values_delta": native_delta,
              "native_values_final": final_profile["native_values"],
              "profile_changed_keys": profile_delta, "history_and_unlock_flags_held": True,
              "source615": history[615], "source615_legacy_override": None,
              "account_changed_columns": account_delta, "selected_account_and_character": "4000000007bad13f/200000000ef35ec8",
              "authentication_note": "Both donor/final rpcn_identities empty; existing normal local-account binding plus actual C17/S18 and expected Titan/quest qualified this account. No provider/credential row was added.",
              "limits": ["Preserved actual root235 ordinary reward; earlier disclosed quest/access preparation is not earned combat.",
                         "Only pre-runtime DB data correction was private DisplayName alignment; login/activity bookkeeping and ordinary action changes are listed.",
                         "Quest retirement/receipt is DB evidence; actual after-wire membership has no tombstone body."]}
    target = ROOT / "evidence/final-state199.json"
    assert not target.exists()
    target.write_text(json.dumps(output, indent=2) + "\n")
    print(json.dumps({"output": str(target), "sha256": hashlib.sha256(target.read_bytes()).hexdigest(),
                      "final_DB_sha256": output["final_DB_sha256"], "table_differences": len(changes)}))


if __name__ == "__main__":
    main()
