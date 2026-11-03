#!/usr/bin/env python3
"""Join the four actual native0196 actions to complete selected references."""
import json
from pathlib import Path
import sys

OWN = Path(__file__).resolve().parent
sys.path.insert(0, str(OWN.parent / "categories001"))
import decode_transfers006 as common


def main():
    trace = common.REPO / ".d1/runlogs/item-flags008/selected-native008.jsonl"
    rows = [json.loads(line) for line in trace.read_text().splitlines()]
    elf = common.ElfImageClient(common.REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf", 0x10000)
    assert common.sha(elf.data) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    decoder = common.NativeSchemaReader(elf)
    keys = {"lock": 0x60000019d4484597, "track": 0x60000019d45798ec}
    records, tables, siblings = {}, {}, {}
    for row in rows:
        if row.get("conn_index") != 0 or row.get("id") != 0x7b:
            continue
        for parent in common.privacy.parse_bap7b_payload(row, bytes.fromhex(row["payload_hex"])):
            if parent.parent_type != 4:
                continue
            assert parent.parent_key == 0x4000000007bad13f
            for index, child in enumerate(parent.children):
                if child.token != 0xeb4b8439 or not child.payload:
                    continue
                assert child.key == 0x200000000ef35ec8
                reader = common.privacy.Reader(child.payload)
                fields = decoder.read(reader, 0x80801714)
                consumed = reader.nbit
                padding = len(child.payload) * 8 - consumed
                assert 0 <= padding <= 7 and reader.u(padding) == 0
                if not fields[3]["present"] or not fields[3]["value"][1]["present"]:
                    continue
                table = fields[3]["value"][1]["value"]
                assert len(table) == 320
                frame = row["frame_order"]
                assert frame not in records
                tables[frame] = table
                siblings[frame] = [(i, ch.token, ch.key, common.sha(ch.payload))
                                   for i, ch in enumerate(parent.children) if i != index]
                selected = {}
                for name, key in keys.items():
                    matches = []
                    for slot, entry in enumerate(table):
                        if not entry[0]["present"]:
                            continue
                        values = [field["value"] for field in entry[0]["value"]]
                        if values[1] == key:
                            matches.append({"slot": slot, "five_wire_fields": values,
                                            "flags": values[4] - 0x80000000})
                    assert len(matches) == 1
                    selected[name] = matches[0]
                records[frame] = {"frame": frame, "time": row["frame_ts"], "context": row["context"],
                                  "parent_type": 4, "parent_key": "4000000007bad13f",
                                  "sequence": parent.sequence, "token": "eb4b8439",
                                  "key": "200000000ef35ec8", "schema": "80801714",
                                  "body_bytes": len(child.payload), "body_sha256": common.sha(child.payload),
                                  "consumed_bits": consumed, "zero_padding_bits": padding,
                                  "next_item_order": fields[3]["value"][0]["value"] - 0x80000000,
                                  "reference_array_length": 320, "selected": selected}
    assert sorted(records) == [46, 114, 152, 249, 315, 365]
    actions = []
    for name, request_frame, publication_frame, response_frame, key_name, flags in [
        ("Lock", 112, 114, 115, "lock", 1),
        ("Track", 150, 152, 153, "track", 2),
        ("Untrack", 313, 315, 316, "track", 0),
        ("Unlock", 363, 365, 366, "lock", 0),
    ]:
        request = next(row for row in rows if row.get("frame_order") == request_frame)
        response = next(row for row in rows if row.get("frame_order") == response_frame)
        wire = bytes.fromhex(request["payload_hex"])
        reader = common.privacy.Reader(wire)
        token, present, key, kind, wire_flags, pad = [reader.u(n) for n in [16, 1, 64, 16, 32, 7]]
        assert len(wire) == 17 and (token, present, key, wire_flags - 0x80000000, pad) == (0x196, 1, keys[key_name], flags, 0)
        assert request["context"] == response["context"]
        reader = common.privacy.Reader(bytes.fromhex(response["payload_hex"]))
        status, token, result, sequence, pad = [reader.u(n) for n in [16, 16, 4, 32, 4]]
        assert (status, token, result, pad) == (200, 0x196, 1, 0)
        before = max(frame for frame in records if frame < request_frame)
        after = records[publication_frame]
        slot = after["selected"][key_name]["slot"]
        changed = [i for i in range(320) if tables[before][i] != tables[publication_frame][i]]
        assert changed == [slot]
        old_fields = [field["value"] for field in tables[before][slot][0]["value"]]
        new_fields = after["selected"][key_name]["five_wire_fields"]
        assert old_fields[:4] == new_fields[:4] and new_fields[4] - 0x80000000 == flags
        assert old_fields[4] ^ new_fields[4] == (1 if key_name == "lock" else 2)
        assert before < request_frame < publication_frame < response_frame
        actions.append({"name": name, "request_frame": request_frame, "publication_frame": publication_frame,
                        "completion_frame": response_frame, "request": request["payload_hex"],
                        "completion": response["payload_hex"], "context": request["context"],
                        "key": f"{key:016x}", "raw_kind": kind, "requested_flags": flags,
                        "prior_reference_frame": before, "changed_slots": changed,
                        "only_reference_field_changed": 4, "completion_after_whole_publication": True})
    assert tables[152] == tables[249]
    assert tables[46] == tables[365]
    assert all(siblings[114] == siblings[frame] for frame in [152, 315, 365])
    assert {record["next_item_order"] for record in records.values()} == {42}
    selections = []
    for row in rows:
        body = bytes.fromhex(row.get("payload_hex", ""))
        if row.get("id") == 10 and body[:2] == b"\x01\xf8":
            assert len(body) == 11 and int.from_bytes(body[2:10], "big") == 0x200000000ef35ec8 and body[10] == 0
            selections.append({key: row[key] for key in ["frame_order", "conn_index", "context", "frame_ts"]})
    assert len(selections) == 2
    output = {"id": "native-item-flags008", "native_pid": 61, "main_connection": 0,
              "source": "current-production-manifest003.json", "build": "server-build008.json",
              "actions": actions, "complete_selected_records": list(records.values()),
              "all320_references_held_across_reselection": True,
              "all320_references_restored_to_initial_values": True,
              "all_API_publication_siblings_byte_identical": True,
              "selected_count_held": 42, "same_character_selections": selections,
              "originals": json.loads((OWN / "selected-originals008.json").read_text()),
              "restoration": json.loads((OWN / "restoration008.json").read_text()),
              "trace": {"path": str(trace.relative_to(common.REPO)), "sha256": common.sha(trace.read_bytes())},
              "limits": ["Same owned level2 Titan/26items and incomplete quest; no bounty/other Track target claim.",
                         "Current tooltip can cache old Lock state until reopened; selected reopened/reselection originals establish persistence.",
                         "Mutation timestamps advance and an explicit false Track preference remains after restoration; no wholeDB rollback.",
                         "Existing tutorial obscures the action footer, but item labels and padlock/quest tracking markers remain readable.",
                         "Unattributed character-render artifacts are separate from these menu-state results.",
                         "Focused SQLite tests passed; no PostgreSQL service was readily available. No fullCI claim."]}
    target = OWN / "native-proof008.json"
    target.write_text(json.dumps(output, indent=2) + "\n")
    print(json.dumps({"path": str(target.relative_to(common.REPO)), "sha256": common.sha(target.read_bytes()),
                      "records": len(records), "actions": len(actions)}))


if __name__ == "__main__":
    main()
