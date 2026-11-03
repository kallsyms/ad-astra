#!/usr/bin/env python3
"""Audit ordinary bootstrap reconciliation separately from the earned mission."""

import hashlib
import json
from pathlib import Path
import sqlite3


ROOT = Path("/tmp/d1-f37-walker111")


def digest(data):
    return hashlib.sha256(data).hexdigest()


def encode(row):
    return json.dumps(row, separators=(",", ":"), ensure_ascii=True,
                      default=lambda value: dict(blob_hex=value.hex())).encode()


def snapshot(path):
    result = dict(path=str(path), bytes=path.stat().st_size,
                  sha256=hashlib.file_digest(path.open("rb"), "sha256").hexdigest(), tables={})
    with sqlite3.connect(path.as_uri() + "?mode=ro", uri=True) as db:
        for name, in db.execute("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name"):
            columns = [r[1] for r in db.execute('PRAGMA table_info("' + name + '")')]
            rows = sorted(digest(encode(row)) for row in db.execute('SELECT * FROM "' + name + '"'))
            result["tables"][name] = dict(columns=columns, rows=len(rows), sha256=digest(encode(rows)))
        raw = db.execute("SELECT state_json FROM game_instances WHERE id=?", ("devils-lair-760355278d91ee667aa95e2a77aa04b9",)).fetchone()[0]
        result["earned_prefix_sha256"] = digest(raw.encode())
    return result


def main():
    names = ["prefield-source065.sqlite", "metadata065.sqlite", "bootstrap-after066.sqlite", "bootstrap-after067.sqlite"]
    stages = [snapshot(ROOT / name) for name in names]
    proof = json.loads((ROOT / "bootstrap-proof066.json").read_text())
    before, after = proof["protected_before"], proof["protected_after"]
    left = json.loads(before["character"]["progression_json"])
    right = json.loads(after["character"]["progression_json"])
    changes = [[i, a, b] for i, (a, b) in enumerate(zip(left["native_values"], right["native_values"])) if a != b]
    assert changes == [[28, 0, 200], [48, 0, 200], [83, 0, 500]]
    table_changes = []
    for a, b in zip(stages, stages[1:]):
        assert a["tables"].keys() == b["tables"].keys()
        changed = [name for name in a["tables"] if a["tables"][name] != b["tables"][name]]
        table_changes.append(dict(before=Path(a["path"]).name, after=Path(b["path"]).name, changed=changed))
    held = ["game_instances", "game_events", "game_event_receipts", "activity_awards"]
    for name in held:
        assert all(s["tables"][name] == stages[0]["tables"][name] for s in stages)
    assert all(s["earned_prefix_sha256"] == "7e1f4c799d8c69143239926041100941b9103a72012b1a708dd1dcbfd8991ffc" for s in stages)
    stable = json.loads((ROOT / "bootstrap-proof067.json").read_text())
    assert stable["protected_before"] == stable["protected_after"]
    stable_changed = table_changes[-1]["changed"]
    assert not any(name.startswith("quest_") or name in held + ["items", "selected_item_references", "characters"] for name in stable_changed)
    result = dict(id="F37-current-character-baseline068", stages=stages, table_changes=table_changes,
                  ordinary_bootstrap_profile_native_values_changes=changes,
                  existing_complete_EssentialElements_ordinary_transition=dict(kind=38712, values=[10,500],
                      retired_key="60000019d457b1aa", successor_key="6ff3f010e6889882"),
                  earlier_failed_live_SelectCharacter_companion="Ordinary EarlyDays38771 condition/transition committed before later definition refusal; preserved in source065",
                  final_baseline="bootstrap-after067.sqlite", final_bootstrap_protected_state_stable=True,
                  held_mission_and_award_tables=held, no_mission_event_or_reward_recredit=True,
                  limits=["Diagnostic CURRENT character baseline, not the untouched historical quest state",
                          "Selector metadata correction and ordinary automatic quest/claim/item/native-value changes are explicit setup",
                          "Offline dummy transport is not native receipt or an F37 visual result"])
    data=(json.dumps(result,indent=2)+"\n").encode()
    (ROOT / "baseline-audit068.json").write_bytes(data)
    print(json.dumps(dict(sha256=digest(data), table_changes=table_changes, mission_and_awards_held=True,
                         native_values_changes=changes, stable=True, final_DB_sha256=stages[-1]["sha256"])))


if __name__ == "__main__":
    main()
