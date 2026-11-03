"""Freeze the closed ordinary Rahool exchange, without another action."""

import hashlib
import json
from pathlib import Path
import shutil
import sqlite3
import subprocess
import sys

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
sys.path[:0] = [str(ROOT), str(ROOT.parent / "shared/tools")]
from inspect_equip_trace import Reader, children
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from prepare_roster_light_trial import stopped, table_hashes

BASE = ROOT / "evidence/cases/eq-cryptarch-sale-001/trial-001"
ELF = Path("/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.ca.elf")


def digest(data):
    return hashlib.sha256(data).hexdigest()


def record(path, value):
    with path.open("x") as stream:
        json.dump(value, stream, indent=2)
        stream.write("\n")


def main():
    stopped()
    restoration = json.loads((BASE / "restoration-receipt.json").read_text())
    assert restoration["both_owned_containers_stopped"]
    prepared = json.loads((BASE / "preparation-receipt.json").read_text())
    input_key = prepared["fixture"]["item"]["runtime_key_hex"]
    expected = prepared["fixture"]["expected_preservation_reward"]
    database = sqlite3.connect("file:" + str(BASE / "server.sqlite") + "?mode=ro", uri=True)
    database.row_factory = sqlite3.Row
    assert database.execute("PRAGMA integrity_check").fetchone()[0] == "ok"
    assert not database.execute("PRAGMA foreign_key_check").fetchall()
    receipts = [dict(row) for row in database.execute("SELECT * FROM vendor_purchases WHERE consumed_key=?", (input_key,))]
    assert len(receipts) == 1
    receipt = receipts[0]
    decision = json.loads(receipt["receipt_json"])
    assert receipt["account_id"] == "local-account" and receipt["character_id"] == "titan-light8"
    assert decision["vendor"] == 17 and decision["sale"] == 113
    grant_key = receipt["granted_key"]
    assert decision["granted_kind"] == expected["rawBAPKind"] == 0x814A
    assert database.execute("SELECT COUNT(*) FROM items WHERE runtime_key_hex=?", (input_key,)).fetchone()[0] == 0
    assert database.execute("SELECT COUNT(*) FROM selected_item_references WHERE runtime_key_hex=?", (input_key,)).fetchone()[0] == 0
    item = dict(database.execute("SELECT * FROM items WHERE runtime_key_hex=?", (grant_key,)).fetchone())
    ref = dict(database.execute("SELECT * FROM selected_item_references WHERE runtime_key_hex=?", (grant_key,)).fetchone())
    assert item["name"] == "Agema Type 1" and item["raw_bap_kind"] == 0x814A
    assert item["owner_account_id"] == "local-account" and item["character_id"] == "titan-light8"
    assert item["container"] == "backpack" and item["stack_count"] == 1
    assert ref["raw_bap_kind"] == 0x814A and ref["meta0"] == 1 and ref["slot"] == 75
    before = sqlite3.connect("file:" + str(BASE / "before-decode.sqlite") + "?mode=ro&immutable=1", uri=True)
    assert before.execute("SELECT COUNT(*) FROM items WHERE raw_bap_kind=33098").fetchone()[0] == 0
    assert database.execute("SELECT COUNT(*) FROM items WHERE raw_bap_kind=33098").fetchone()[0] == 1
    before_tables, after_tables = table_hashes(before), table_hashes(database)
    before.close()
    closed = BASE / "closed-state.sqlite"
    closed.touch(exist_ok=False)
    backup = sqlite3.connect(closed)
    database.backup(backup)
    assert table_hashes(backup) == after_tables
    backup.close()
    database.close()

    raw = (BASE / "traces/decrypted_bap.jsonl").read_bytes()
    frames = [json.loads(line) for line in raw.splitlines()]
    requests = [row for row in frames if row.get("direction") == "client_to_server" and row.get("id") == 10
                and row.get("payload_hex", "").startswith("0385")]
    assert len(requests) == 1
    request = requests[0]
    Reader.u = Reader.uint
    reader = Reader(bytes.fromhex(request["payload_hex"]))
    assert reader.uint(16) == 0x0385 and reader.uint(8) - 128 == 17 and reader.uint(16) - 32768 == 113
    assert reader.uint(1) == 1
    timestamp = reader.uint(64)
    assert timestamp == decision["timestamp"] and decision["has_timestamp"]
    assert reader.uint(len(bytes.fromhex(request["payload_hex"])) * 8 - reader.position) == 0
    assert receipt["request_id"].endswith("/" + str(request["context"]))
    completions = [row for row in frames if row.get("direction") == "server_to_client" and row.get("id") == 11
                   and row.get("context") == request["context"] and row.get("payload_hex") == "00c803851800000000"]
    assert len(completions) == 1
    assert digest(ELF.read_bytes()) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    output = BASE / "native-after-decode"
    output.mkdir()
    publications, tombstones, target_items = [], [], []
    for frame in frames:
        if frame.get("direction") != "server_to_client" or frame.get("id") != 123:
            continue
        for parent, parent_key, sequence, flags, token, key, body in children(bytes.fromhex(frame["payload_hex"])):
            if token == 0x0EB6AC38 and key == int(input_key, 16):
                target_items.append({"frame_order": frame["frame_order"], "bytes": len(body), "sha256": digest(body)})
                if not body:
                    tombstones.append({"frame_order": frame["frame_order"], "key": input_key, "sequence": sequence})
            if frame["frame_order"] <= request["frame_order"] or token not in (0x0EB6AC38, 0xEB4B8439):
                continue
            if token == 0x0EB6AC38 and key != int(grant_key, 16):
                continue
            if token == 0xEB4B8439 and key != 0x200000000EF35EC8:
                continue
            if not body:
                continue
            assert parent == 4 and parent_key == 0x4000000007BAD13F
            reader = Reader(body)
            schema = 0x80801732 if token == 0x0EB6AC38 else 0x80801743
            fields = native.read(reader, schema)
            bits = reader.position
            padding = len(body) * 8 - bits
            assert 0 <= padding < 8 and reader.uint(padding) == 0
            entry = {"frame_order": frame["frame_order"], "context": frame["context"],
                     "parent": parent, "parent_key": f"{parent_key:016x}", "sequence": sequence,
                     "token": f"{token:08x}", "key": f"{key:016x}", "schema": f"{schema:08x}",
                     "bytes": len(body), "native_bits": bits, "sha256": digest(body)}
            if token == 0x0EB6AC38:
                assert fields[0]["value"] == int(grant_key, 16) and fields[3]["value"] == 0x814A
            else:
                value = fields[0]["value"][3]["value"][1]["value"][75][0]["value"]
                assert value[0]["value"] == 0x814A and value[1]["value"] == int(grant_key, 16)
                assert value[2]["value"] - 0x80000000 == 1
                entry["granted_reference"] = {"slot": 75, "kind": 0x814A, "key": grant_key, "count": 1,
                                              "item_order": value[3]["value"] - 0x80000000}
            stem = str(frame["frame_order"]) + "-" + f"{token:08x}-{key:016x}"
            (output / (stem + ".body.bin")).write_bytes(body)
            (output / (stem + ".native.json")).write_text(json.dumps(fields, indent=2) + "\n")
            publications.append(entry)
    assert len(tombstones) == 1
    assert any(row["token"] == "0eb6ac38" for row in publications)
    assert any(row["token"] == "eb4b8439" for row in publications)
    assert {row["sha256"] for row in target_items if row["bytes"]} == {"30c6b19ba24158933ef3beef99a60afa57b5910f732e15f141985b6dc73cc14b"}
    assert all(row["frame_order"] < request["frame_order"] for row in target_items if row["bytes"])
    record(BASE / "closed-transaction-receipt.json", {
        "request": request, "completion": completions[0], "decoded_timestamp": timestamp,
        "transaction": receipt, "committed_granted_item": item, "committed_reference": ref,
        "input_item_publications": target_items, "input_tombstone": tombstones,
        "complete_native_publications": publications, "output_kind_absent_before_present_once_after": True,
        "changed_tables_since_before_decode": [key for key in before_tables if before_tables[key] != after_tables[key]],
        "before_tables": before_tables, "final_tables": after_tables,
        "closed_snapshot_rows_equal": True, "closed_snapshot_sha256": digest(closed.read_bytes()),
        "trace_sha256": digest(raw), "trace_bytes": len(raw), "both_containers_stopped": True,
        "video_limit": {"last_write_unix": (BASE / "client/decode-observation.mp4").stat().st_mtime,
                        "request_unix": request["frame_ts"], "action_captured": False,
                        "claim": "Setup-only clip ended before Cross. Original pre/post panel and unique output tooltip supply the visual join; no toast or video-action claim."},
        "scope": "Observed one normal supported17/113 exchange, not an isolated catalog/selector mutation, earned input, retail roll weights, general item-stat or other policy proof."})
    states = json.loads(subprocess.check_output(["docker", "inspect", "d1-visual-semantics-equipment-20261026-server"], text=True))
    with (BASE / "server.log").open("xb") as stream:
        subprocess.run(["docker", "logs", "--since", states[0]["State"]["StartedAt"],
                        "d1-visual-semantics-equipment-20261026-server"], stdout=stream, stderr=subprocess.STDOUT, check=True)
    print(json.dumps({"request_frame": request["frame_order"], "completion_frame": completions[0]["frame_order"],
                      "grant_key": grant_key, "trace_sha256": digest(raw),
                      "complete_native_publications": publications}, indent=2))


if __name__ == "__main__":
    main()
