"""Decode the closed selected-reference Kind trial's original records and held DB state."""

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

CASE = ROOT / "evidence/cases/eq-selected-reference-kind-001/trial-002"
ELF = Path("/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.ca.elf")
ITEM = 0x60000019D4579372
CHARACTER = 0x200000000EF35EC8


def sha(data):
    return hashlib.sha256(data).hexdigest()


def plain(value):
    if isinstance(value, dict) and "present" in value:
        return plain(value.get("value")) if value["present"] else None
    if isinstance(value, list):
        return [plain(child) for child in value]
    return value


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
            "sha256": sha(body), "plain": plain(fields), "native_fields": fields}


def table_rows(connection, table):
    quoted = '"' + table.replace('"', '""') + '"'
    rows = [dict(row) for row in connection.execute("SELECT * FROM " + quoted)]
    return sorted(rows, key=lambda row: json.dumps(row, sort_keys=True))


def database_receipt():
    snapshots = {}
    for phase in ("A-before", "B-before", "A2-before", "final"):
        connection = sqlite3.connect("file:" + str(CASE / (phase + ".sqlite")) + "?mode=ro&immutable=1", uri=True)
        connection.row_factory = sqlite3.Row
        assert connection.execute("PRAGMA integrity_check").fetchone()[0] == "ok"
        snapshots[phase] = {"hashes": table_hashes(connection),
                            "rows": {name: table_rows(connection, name) for name in table_hashes(connection)}}
        connection.close()
    measured = ("items", "item_talent_state", "character_equipment", "selected_item_references",
                "account_currencies", "item_talent_upgrades", "character_inventory_state")
    first = snapshots["A-before"]
    for phase, snapshot in snapshots.items():
        for table in measured:
            assert snapshot["rows"][table] == first["rows"][table], (phase, table)
    changes = {}
    for phase, snapshot in snapshots.items():
        changes[phase] = {name: {"before": first["rows"][name], "after": snapshot["rows"][name]}
                          for name in first["rows"] if first["rows"][name] != snapshot["rows"][name]}
    return {"measured_tables_exactly_held": measured,
            "all_table_hashes": {phase: snapshot["hashes"] for phase, snapshot in snapshots.items()},
            "other_table_differences_from_A_before": changes,
            "held_target_item": next(row for row in first["rows"]["items"] if row["runtime_key_hex"] == f"{ITEM:016x}"),
            "held_target_talents": next(row for row in first["rows"]["item_talent_state"] if row["item_id"] == f"{ITEM:016x}")}


def main():
    assert sha(ELF.read_bytes()) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    output = CASE / "closed-native-review001"
    output.mkdir()
    Reader.u = Reader.uint
    native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    raw = (CASE / "traces/decrypted_bap.jsonl").read_bytes()
    frames = [json.loads(line) for line in raw.splitlines()]
    items, world, selected, actions, envelopes = [], [], [], [], []
    for frame in frames:
        body = bytes.fromhex(frame.get("payload_hex", ""))
        if frame.get("direction") == "client_to_server" and frame.get("id") == 10:
            token = int.from_bytes(body[:2], "big")
            actions.append({"frame_order": frame["frame_order"], "token": f"{token:04x}", "bytes": len(body)})
            assert token not in (0x0192, 0x0193, 0x0195, 0x0321, 0x0322, 0x0388), "Unexpected transaction input"
        if frame.get("direction") != "server_to_client" or frame.get("id") != 123:
            continue
        rows = list(children(body))
        envelopes.append({"frame_order": frame["frame_order"], "children": [
            {"parent": parent, "parent_key": f"{parent_key:016x}", "sequence": sequence,
             "flags": flags, "token": f"{token:08x}", "key": f"{key:016x}", "bytes": len(child), "sha256": sha(child)}
            for parent, parent_key, sequence, flags, token, key, child in rows]})
        for index, (parent, parent_key, sequence, flags, token, key, child) in enumerate(rows):
            schema = None
            destination = None
            if token == 0x0EB6AC38 and key == ITEM:
                schema, destination = 0x80801732, items
            elif token == 0x30D274D2 and key == CHARACTER:
                schema, destination = 0x808017FD, world
            elif token == 0xEB4B8439 and key == CHARACTER:
                schema, destination = 0x80801714, selected
            if destination is None:
                continue
            record = {"frame_order": frame["frame_order"], "context": frame["context"],
                      "child_index": index, "parent": parent, "parent_key": f"{parent_key:016x}",
                      "sequence": sequence, "flags": flags, "token": f"{token:08x}", "key": f"{key:016x}",
                      "decoded": decode(native, child, schema)}
            stem = f"{frame['frame_order']}-{index}-{token:08x}"
            (output / (stem + ".body.bin")).write_bytes(child)
            destination.append(record)
    assert items and world and selected
    phases = {}
    for phase in ("A", "B", "A2"):
        expected = json.loads((CASE / (phase + "-original-frame.json")).read_text())["frame_order"]
        phases[phase] = next(record for record in selected if record["frame_order"] == expected)
        assert phases[phase]["decoded"]["sha256"] == sha((CASE / (phase + ".original-selected.bin")).read_bytes())
    delta = differences(phases["A"]["decoded"]["plain"], phases["B"]["decoded"]["plain"])
    assert delta == [{"path": "/3/1/93/0/0", "before": 36366, "after": 36375}], delta
    assert phases["A"]["decoded"] == phases["A2"]["decoded"]
    phase_frames = {record["frame_order"] for record in phases.values()}
    assert len({record["decoded"]["sha256"] for record in items}) == 1
    assert items[0]["decoded"]["sha256"] == "4c48a2e11bbf90560bfe5b6c24ae33eabd309b3cf5f1eff1853da2aae4abcc3a"
    assert len({record["decoded"]["sha256"] for record in world}) == 1, "World publication changed"
    def leaves(v,path=""):
        if isinstance(v,list): return [x for i,c in enumerate(v) for x in leaves(c,path+"/"+str(i))]
        return [] if v is None else [(path,v)]
    for name, record in phases.items():
        assert leaves(record["decoded"]["plain"]) == [("/3/1/93/0/0",36375 if name=="B" else 36366)]
    for record in selected:
        if record["frame_order"] < min(phase_frames): continue
        fields = record["decoded"]["plain"]
        if fields[3] is None or fields[3][1] is None: continue
        target = fields[3][1][93][0]
        if any(v is not None for v in target):
            assert record["frame_order"] in phase_frames, "Uncontrolled target reference publication during treatment"
    initial = selected[0]["decoded"]["plain"]
    assert initial[3][0] == 0x8000003e
    assert initial[3][1][93][0] == [36366,ITEM,0x80000001,0x80000039,0x80000000]
    selected_summary = [{"frame_order": record["frame_order"], "bytes": record["decoded"]["bytes"],
                         "present_fields": [index for index, value in enumerate(record["decoded"]["plain"]) if value is not None]}
                        for record in selected]
    receipt = {"canonical": "equipment::sym_cc658870137f6645614229d3",
               "source_ids": ["sym_cc658870137f6645614229d3"], "trace_sha256": sha(raw),
               "pristine_elf_sha256": sha(ELF.read_bytes()), "native_delta": delta,
               "A2_complete_sparse_selected_exactly_restores_A": True, "all_original_target_items": items,
               "all_original_World": world, "all_original_selected": selected,
               "selected_publication_summary": selected_summary,
               "no_uncontrolled_target_reference_update_during_measurement": True,
               "all_resource_envelopes": envelopes, "all_client_method_tokens": actions,
               "database": database_receipt(),
               "limit": "Selected-reference Kind diagnostic only; item child RawKind remains 8e0e, with key/count/order/flags/header and all World/item/talent state held. B intentionally disagrees with the independent child kind. No equip/use/grant, gameplay, malformedness, interchangeability or retail-validity claim. Actual settled tooltip effect is described separately from this original-wire/DB receipt."}

    (output / "receipt.json").write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps({"trace_sha256": sha(raw), "native_delta": delta, "item_frames": [r["frame_order"] for r in items],
                      "world_frames": [r["frame_order"] for r in world], "selected_frames": [r["frame_order"] for r in selected],
                      "database_held": receipt["database"]["measured_tables_exactly_held"]}, indent=2))


if __name__ == "__main__":
    main()
