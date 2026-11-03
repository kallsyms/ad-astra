"""Decode the closed reputation experiment; preserve an inconclusive UI result."""

import hashlib
import json
from pathlib import Path
import sqlite3
import sys

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
sys.path[:0] = [str(ROOT), str(ROOT.parent / "shared/tools")]
from inspect_equip_trace import Reader, children
from offline_schema_record import NativeSchemaReader
from prepare_roster_light_trial import table_hashes
from resolve_bap7b_descriptors import ElfImageClient

CASE = ROOT / "evidence/cases/eq-character-progression-values-001/trial-001"
ELF = Path("/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.ca.elf")
CHARACTER = 0x200000000EF35EC8
PARENT = 0x4000000007BAD13F


def sha(data):
    return hashlib.sha256(data).hexdigest()


def plain(value):
    if isinstance(value, dict) and "present" in value:
        return plain(value.get("value")) if value["present"] else None
    return [plain(child) for child in value] if isinstance(value, list) else value


def differences(left, right, path=""):
    if isinstance(left, list) and isinstance(right, list) and len(left) == len(right):
        return [row for index, pair in enumerate(zip(left, right))
                for row in differences(*pair, path + "/" + str(index))]
    return [] if left == right else [{"path": path, "before": left, "after": right}]


def decode(native, body, schema):
    reader = Reader(body)
    fields = native.read(reader, schema)
    consumed = reader.position
    padding = len(body) * 8 - consumed
    assert 0 <= padding < 8 and reader.uint(padding) == 0
    return {"schema": f"{schema:08x}", "bytes": len(body), "native_bits": consumed,
            "padding_bits": padding, "sha256": sha(body), "plain": plain(fields)}


def database_receipt():
    snapshots = {}
    for phase in ("A-before", "B-before", "A2-before", "final"):
        path = CASE / (phase + ".sqlite")
        connection = sqlite3.connect("file:" + str(path) + "?mode=ro&immutable=1", uri=True)
        connection.row_factory = sqlite3.Row
        assert connection.execute("PRAGMA integrity_check").fetchone()[0] == "ok"
        assert not connection.execute("PRAGMA foreign_key_check").fetchall()
        hashes = table_hashes(connection)
        rows = {}
        for table in hashes:
            quoted = '"' + table.replace('"', '""') + '"'
            rows[table] = sorted([dict(row) for row in connection.execute("SELECT * FROM " + quoted)],
                                 key=lambda row: json.dumps(row, sort_keys=True))
        connection.close()
        snapshots[phase] = {"file_sha256": sha(path.read_bytes()), "table_hashes": hashes, "rows": rows}
    first = snapshots["A-before"]
    changes = {}
    for phase, snapshot in snapshots.items():
        changes[phase] = {table: {"before": first["rows"][table], "after": snapshot["rows"][table]}
                          for table in first["rows"] if first["rows"][table] != snapshot["rows"][table]}
        assert set(changes[phase]) <= {"activity_sessions", "resource_sequences"}, (phase, changes[phase].keys())
    character = next(row for row in first["rows"]["characters"] if row["id"] == "titan-light8")
    assert json.loads(character["progression_json"])["initial_progressions"][13] == [0, 0, 0]
    assert not [row for row in first["rows"]["reward_progressions"]
                if row["character_id"] == "titan-light8" and row["slot"] == 13]
    return {"table_count": len(first["table_hashes"]),
            "all_snapshot_hashes": {phase: {key: value for key, value in row.items() if key != "rows"}
                                    for phase, row in snapshots.items()},
            "all_other_semantic_tables_exactly_held": True,
            "only_table_differences_from_A_before": changes,
            "source_progression_slot13_held": [0, 0, 0], "progression_DB_mutation": False}


def main():
    assert sha(ELF.read_bytes()) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    output = CASE / "closed-native-review001"
    output.mkdir()
    Reader.u = Reader.uint
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    raw = (CASE / "traces/decrypted_bap.jsonl").read_bytes()
    selected, world, items, methods, envelopes = [], [], [], [], []
    for line in raw.splitlines():
        frame = json.loads(line)
        payload = bytes.fromhex(frame.get("payload_hex", ""))
        if frame.get("direction") == "client_to_server" and frame.get("id") == 10:
            token = int.from_bytes(payload[:2], "big")
            methods.append({"frame_order": frame["frame_order"], "token": f"{token:04x}", "bytes": len(payload)})
            assert token not in (0x0192, 0x0193, 0x0195, 0x0321, 0x0322, 0x0385, 0x0388)
        if frame.get("direction") != "server_to_client" or frame.get("id") != 123:
            continue
        rows = list(children(payload))
        envelopes.append({"frame_order": frame["frame_order"], "children": [
            {"parent": parent, "parent_key": f"{parent_key:016x}", "sequence": sequence,
             "flags": flags, "token": f"{token:08x}", "key": f"{key:016x}",
             "bytes": len(body), "sha256": sha(body)}
            for parent, parent_key, sequence, flags, token, key, body in rows]})
        for index, (parent, parent_key, sequence, flags, token, key, body) in enumerate(rows):
            if not body:
                continue
            destination = None
            if token == 0xEB4B8439 and key == CHARACTER:
                assert parent == 4 and parent_key == PARENT
                destination, schema = selected, 0x80801714
            elif token == 0x30D274D2 and key == CHARACTER:
                destination, schema = world, 0x808017FD
            elif token == 0x0EB6AC38:
                destination, schema = items, 0x80801732
            if destination is None:
                continue
            record = {"frame_order": frame["frame_order"], "context": frame["context"],
                      "child_index": index, "parent": parent, "parent_key": f"{parent_key:016x}",
                      "sequence": sequence, "flags": flags, "token": f"{token:08x}", "key": f"{key:016x}",
                      "decoded": decode(native, body, schema)}
            stem = f"{frame['frame_order']}-{index}-{token:08x}-{key:016x}"
            (output / (stem + ".body.bin")).write_bytes(body)
            destination.append(record)
    assert selected and world and items
    phases = {}
    for phase in ("A", "B", "A2"):
        frame = json.loads((CASE / (phase + "-original-frame.json")).read_text())
        record = next(row for row in selected if row["frame_order"] == frame["frame_order"])
        assert record["decoded"]["sha256"] == sha((CASE / (phase + ".original-selected.bin")).read_bytes())
        assert record["decoded"]["bytes"] == 34 and record["decoded"]["native_bits"] == 269
        phases[phase] = record
    delta = differences(phases["A"]["decoded"]["plain"], phases["B"]["decoded"]["plain"])
    assert delta == [{"path": "/8/1/13/0/0", "before": 2147483648, "after": 2147485148}], delta
    assert phases["A"]["decoded"] == phases["A2"]["decoded"]
    phase_frames = {row["frame_order"] for row in phases.values()}
    first_frame = min(phase_frames)
    touches = []
    for record in selected:
        fields = record["decoded"]["plain"]
        if fields[8] is None:
            continue
        assert fields[8][0] == 37
        row = fields[8][1][13][0]
        assert row[3] is None or row[3] == 32894
        assert all(value is None or value == 2147483648 for value in row[1:3])
        if row[0] is not None:
            touches.append({"frame_order": record["frame_order"], "tuple": row,
                            "body_sha256": record["decoded"]["sha256"]})
            assert record["frame_order"] < first_frame or record["frame_order"] in phase_frames
    assert len({row["decoded"]["sha256"] for row in world}) == 1
    assert all(row["frame_order"] < first_frame for row in world + items)
    receipt = {"canonical": "equipment::sym_8d3165d6550d4f47ecfa3957",
               "status": "scoped_inconclusive_visual", "trace_sha256": sha(raw),
               "pristine_elf_sha256": sha(ELF.read_bytes()), "native_delta": delta,
               "A2_complete_sparse_body_exactly_restores_A": True,
               "phase_frames": {phase: row["frame_order"] for phase, row in phases.items()},
               "all_selected_progression13_touches": touches,
               "no_other_target_tuple_write_or_overwrite": True,
               "all_original_selected": selected, "all_original_World": world,
               "all_original_items": items, "all_resource_envelopes": envelopes,
               "all_client_method_tokens": methods, "database": database_receipt(),
               "actual_UI": "A0, B1500 and restored A2zero show the same named descriptive Crypto-Archeology Reputation popup. B and A2 ordinary close/reopen likewise show no numeric rank or bar. No reputation recipient application, rejection, cache precedence or absence is inferred from the unchanged UI.",
               "limits": ["No earned reputation, reward transaction or purchase.",
                          "Only Values[0] at slot13 was treated; sibling counters and definition126 held.",
                          "The exact native widget consumer remains unjoined.",
                          "NPC material/render artifact existed before treatment and is not a Values effect.",
                          "Embedded package-derived curve provenance is source-only; no new raw table qualification."]}
    (output / "receipt.json").write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps({"trace_sha256": sha(raw), "phase_frames": receipt["phase_frames"],
                      "native_delta": delta, "selected_records": len(selected), "world_records": len(world),
                      "item_records": len(items), "all_database_tables": receipt["database"]["table_count"]}))


if __name__ == "__main__":
    main()
