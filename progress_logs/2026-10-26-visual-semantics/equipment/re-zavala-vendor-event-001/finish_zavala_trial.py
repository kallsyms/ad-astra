"""Decode the closed ordinary Zavala action and its later cleanup refusal.

This reads original packets and stopped SQLite snapshots. It sends no input,
repeats no action and does not change server source or persistent state.
"""

import hashlib
import json
from pathlib import Path
import sqlite3
import sys


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
sys.path[:0] = [str(ROOT), str(ROOT.parent / "shared/tools")]
from inspect_equip_trace import Reader, children
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from prepare_roster_light_trial import stopped, table_hashes

CASE = ROOT / "evidence/cases/eq-zavala-vendor-event-001/trial-002"
ELF = Path("/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.ca.elf")
OLD = "60000019d457b332"
REWARD = "60000019d457b346"
INTERMEDIATE = "60000019d457b347"
FINAL = "60000019d457b348"


def sha(data):
    return hashlib.sha256(data).hexdigest()


def write(path, value):
    with path.open("x") as stream:
        json.dump(value, stream, indent=2)
        stream.write("\n")


def database(path):
    connection = sqlite3.connect("file:" + str(path) + "?mode=ro&immutable=1", uri=True)
    connection.row_factory = sqlite3.Row
    assert connection.execute("PRAGMA integrity_check").fetchone()[0] == "ok"
    assert not connection.execute("PRAGMA foreign_key_check").fetchall()
    return connection


def bits(blob):
    return "".join(f"{byte:08b}" for byte in blob)


def main():
    stopped()
    assert json.loads((CASE / "restoration-receipt.json").read_text())["both_owned_containers_stopped"]
    raw = (CASE / "traces/decrypted_bap.jsonl").read_bytes()
    assert sha(raw) == "55dbc6c458f0c71170326cce73746cbca683a517c014a8d150ac1c0a45e0d3f2"
    frames = [json.loads(line) for line in raw.splitlines()]
    by_order = {row["frame_order"]: row for row in frames if "frame_order" in row}
    requests = [row for row in frames if row.get("direction") == "client_to_server"
                and row.get("id") == 10 and row.get("payload_hex", "").startswith("0388")]
    assert len(requests) == 1 and requests[0]["frame_order"] == 1852
    assert requests[0]["payload_hex"] == "038889801c80008000007100"
    assert by_order[1854]["context"] == requests[0]["context"] == 317
    assert by_order[1854]["payload_hex"] == "00c803881800000000"

    output = CASE / "closed-native-review002"
    output.mkdir()
    for order in range(1852, 1869):
        write(output / f"frame-{order}.json", by_order[order])
    assert sha(ELF.read_bytes()) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    Reader.u = Reader.uint
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    target_keys = {int(key, 16) for key in (OLD, REWARD, INTERMEDIATE, FINAL)}
    publications = []
    for frame in frames:
        if frame.get("direction") != "server_to_client" or frame.get("id") != 123:
            continue
        for child_index, child in enumerate(children(bytes.fromhex(frame["payload_hex"]))):
            parent, parent_key, sequence, flags, token, key, body = child
            if not (token == 0x0EB6AC38 and key in target_keys or
                    token == 0xEB4B8439 and key == 0x200000000EF35EC8):
                continue
            entry = {"frame": frame["frame_order"], "child_index": child_index, "parent": parent,
                     "parent_key": f"{parent_key:016x}", "sequence": sequence,
                     "token": f"{token:08x}", "key": f"{key:016x}",
                     "bytes": len(body), "sha256": sha(body), "tombstone": not body}
            if body:
                schema = 0x80801732 if token == 0x0EB6AC38 else 0x80801743
                reader = Reader(body)
                fields = native.read(reader, schema)
                entry["schema"] = f"{schema:08x}"
                entry["native_bits"] = reader.position
                padding = len(body) * 8 - reader.position
                assert 0 <= padding < 8 and reader.uint(padding) == 0
                stem = f"{frame['frame_order']}-{child_index}-{token:08x}-{key:016x}"
                (output / (stem + ".body.bin")).write_bytes(body)
                write(output / (stem + ".native.json"), fields)
            publications.append(entry)
    assert any(row["frame"] == 1853 and row["key"] == OLD and row["tombstone"] for row in publications)
    assert any(row["frame"] == 1853 and row["key"] == REWARD and not row["tombstone"] for row in publications)

    # Parse the exact C08/C09 extents independently of their semantic labels.
    claim = bytes.fromhex(by_order[1861]["payload_hex"])
    purge = bytes.fromhex(by_order[1867]["payload_hex"])
    assert int.from_bytes(claim[9:13], "big") == 0x17
    assert int.from_bytes(purge[9:13], "big") == 0x1A
    assert int.from_bytes(claim[13:17], "big") == len(claim) - 17 == 1538
    assert int.from_bytes(purge[13:17], "big") == len(purge) - 21 == 1537
    claim_bits, purge_bits = bits(claim[17:]), bits(purge[21:])
    claim_mask, purge_mask = claim_bits[8:12296], purge_bits[3:12291]
    assert claim_mask == purge_mask
    assert int(claim_bits[12296:12299], 2) - 1 == 4
    assert int(purge_bits[:3], 2) == 5
    assert claim_bits[12299:] == purge_bits[12291:] == "00000"
    cleanup = {"claim_frame": 1861, "leave_frame": 1865, "purge_frame": 1867,
               "claim_epoch": int(claim_bits[:8], 2), "claim_kind": 4, "purge_kind": 5,
               "complete_mask_equal": True,
               "set_entity_bits": [i for i, value in enumerate(purge_mask) if value == "1"],
               "claim_body_sha256": sha(claim[17:]), "purge_body_sha256": sha(purge[21:]),
               "success_to_leave_ms": (by_order[1865]["frame_ts"] - by_order[1854]["frame_ts"]) * 1000,
               "leave_to_purge_ms": (by_order[1867]["frame_ts"] - by_order[1865]["frame_ts"]) * 1000}

    before = database(CASE / "before-Zavala-dialog.sqlite")
    final = database(CASE / "final.sqlite")
    before_tables, final_tables = table_hashes(before), table_hashes(final)
    item_rows = lambda connection: {row["runtime_key_hex"]: dict(row) for row in connection.execute("SELECT * FROM items")}
    old_items, new_items = item_rows(before), item_rows(final)
    assert set(old_items) - set(new_items) == {OLD}
    assert set(new_items) - set(old_items) == {REWARD, FINAL}
    changed_existing = [key for key in old_items.keys() & new_items.keys() if old_items[key] != new_items[key]]
    assert not changed_existing
    assert new_items[REWARD]["raw_bap_kind"] == 33124 and new_items[REWARD]["public_hash"] == 1599594921
    claim_row = dict(final.execute("SELECT * FROM quest_reward_claims WHERE step_hash=?", (4119986712,)).fetchone())
    receipt = json.loads(claim_row["receipt_json"])
    assert receipt["granted_items"] == [REWARD] and receipt["retired_keys"] == [OLD]
    assert receipt["successor_key"] == INTERMEDIATE
    references = [dict(row) for row in final.execute("SELECT * FROM selected_item_references WHERE runtime_key_hex IN (?,?)", (REWARD, FINAL))]
    write(output / "closed-action-review.json", {
        "status": "Observed one ordinary eligible action; committed, published and acknowledged before a later cleanup refusal.",
        "request": requests[0], "completion": by_order[1854], "publications": publications,
        "cleanup": cleanup, "claim": claim_row, "reward_item": new_items[REWARD],
        "final_quest_item": new_items[FINAL], "references": references,
        "removed_items": [OLD], "added_items": [REWARD, FINAL], "changed_existing_items": changed_existing,
        "before_tables": before_tables, "final_tables": final_tables,
        "changed_tables": [table for table in before_tables if before_tables[table] != final_tables[table]],
        "trace_sha256": sha(raw), "trace_bytes": len(raw),
        "limits": ["No completed reward UI pass: original post-action screen is Pony.",
                   "The cleanup rejection does not establish why the client first chose to leave.",
                   "Prepared level 20 naturally advances the intermediate Reach Level 4 step; final native value 36 is 400.",
                   "EventIndex is a scoped ordinary action/source association, not an isolated selector treatment."]})
    before.close()
    final.close()
    print(json.dumps({"output": str(output), "publications": publications, "cleanup": cleanup,
                      "added_items": [REWARD, FINAL], "existing_items_held": True}, indent=2))


if __name__ == "__main__":
    main()
