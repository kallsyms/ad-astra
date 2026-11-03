"""Export only ordinary World builder inputs from the closed source DB, read-only."""

from pathlib import Path
import hashlib
import json
import sqlite3


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
SOURCE = ROOT / "evidence/server/variant2-run002-final-closed-20261027/server.sqlite"
SOURCE_SHA = "bb93b3d62e277b987bdd565d5c9cd06e447ece7d7ba4ffe578ca3379e927be39"
OUTPUT = ROOT / "attack-source/v2/internal/bap/testdata/visual_attack_context.json"


def main():
    if hashlib.sha256(SOURCE.read_bytes()).hexdigest() != SOURCE_SHA or OUTPUT.exists():
        raise RuntimeError("source hash or exclusive output guard")
    db = sqlite3.connect("file:" + str(SOURCE) + "?mode=ro&immutable=1", uri=True)
    db.row_factory = sqlite3.Row
    character = dict(db.execute("SELECT * FROM characters WHERE runtime_key_hex=?",
                               ("200000000ef35ec8",)).fetchone())
    cid, owner = character["id"], character["account_id"]
    items = []
    for row in db.execute("""
        SELECT * FROM items
        WHERE (character_id=? OR container='vault') AND owner_account_id=?
        ORDER BY container,bucket,id
        """, (cid, owner)):
        item = dict(row)
        item["character_id"] = item["character_id"] or ""
        item["locked"] = bool(item["locked"])
        visual = db.execute("SELECT state_json FROM item_visual_state WHERE item_id=?",
                            (item["id"],)).fetchone()
        if visual is not None:
            item["dyes"] = json.loads(visual[0])
        items.append(item)
    talents = [{"RuntimeKeyHex": row[0], "State": json.loads(row[1])}
               for row in db.execute("""
                   SELECT i.runtime_key_hex,t.state_json FROM items i
                   JOIN item_talent_state t ON t.item_id=i.id
                   WHERE (i.character_id=? OR i.container='vault') AND i.owner_account_id=?
                   ORDER BY i.runtime_key_hex
                   """, (cid, owner))]
    progress = [[0, 0, 0] for _ in range(127)]
    initial = json.loads(character["progression_json"]).get("initial_progressions", [])
    if len(initial) > 127:
        raise RuntimeError("initial progression bound")
    progress[:len(initial)] = initial
    overrides = list(db.execute("SELECT slot,value0,value1,value2 FROM reward_progressions "
                                "WHERE character_id=?", (cid,)))
    for row in overrides:
        if not 0 <= row[0] < 127:
            raise RuntimeError("stored progression bound")
        progress[row[0]] = list(row[1:])
    db.close()
    if hashlib.sha256(SOURCE.read_bytes()).hexdigest() != SOURCE_SHA:
        raise RuntimeError("source DB changed during read-only export")
    raw = (json.dumps(dict(character=character, items=items, talents=talents,
                           progressions=progress), indent=2) + "\n").encode()
    with OUTPUT.open("xb") as stream:
        stream.write(raw)
    receipt = dict(source=str(SOURCE), source_sha256=SOURCE_SHA, output=str(OUTPUT),
                   sha256=hashlib.sha256(raw).hexdigest(), bytes=len(raw), items=len(items),
                   talents=len(talents), progression_slots=len(progress),
                   reward_override_rows=len(overrides), source_unchanged=True,
                   scope="Exact typed builder inputs only. No account tokens, credentials or DB mutation.")
    target = ROOT / "evidence/attack-probe-staging-001/context-export-receipt.json"
    with target.open("x") as stream:
        stream.write(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps(receipt, indent=2))


if __name__ == "__main__":
    main()
