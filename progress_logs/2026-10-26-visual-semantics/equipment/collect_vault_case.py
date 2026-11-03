#!/usr/bin/env python3
"""Read original native vault actions, membership tables and keyed DB controls."""

import copy
import hashlib
import json
import sqlite3
from pathlib import Path

from collect_scalar_case import differences
from inspect_equip_trace import Reader, children, decode


CASE = Path("/run/evidence/cases/eq-vault-roundtrip-001")
TRACE = CASE / "decrypted_bap.frozen.jsonl"
SCHEMA = Path("/run/lock-source/internal/bapwire/schema.json")
TOKENS = {0x30D274D2: 0x808017FD, 0xEB4B8439: 0x80801714, 0xB5DF2907: 0x808018C7}
ACTIONS = (("special_rejected", 9256), ("primary_store", 9381),
           ("primary_take", 9443), ("chest_store", 9546), ("chest_take", 9622))
KEY_FIELDS = {"items": ("id",), "selected_item_references": ("runtime_key_hex",),
              "character_inventory_state": ("character_id",)}


def digest(data):
    return hashlib.sha256(data).hexdigest()


def normalized_state(state):
    result = copy.deepcopy(state)
    for table, rows in result.items():
        for row in rows:
            if isinstance(row, dict):
                row.pop("created_at", None)
                row.pop("updated_at", None)
        if table in KEY_FIELDS:
            result[table] = {"/".join(str(row[key]) for key in KEY_FIELDS[table]): row for row in rows}
    return result


def publications(frame, definitions):
    result = []
    for parent, parent_key, sequence, flags, token, key, body in children(bytes.fromhex(frame["payload_hex"])):
        if token not in TOKENS or not body:
            continue
        fields = decode(Reader(body), definitions, TOKENS[token])
        result.append({"frame_order": frame["frame_order"], "token": f"{token:08x}",
                       "key": f"{key:016x}", "parent_type": parent, "parent_key": f"{parent_key:016x}",
                       "sequence": sequence, "flags": flags, "body_bytes": len(body),
                       "body_sha256": digest(body), "encoded_fields": fields})
    return result


def update_tables(tables, publication):
    fields, token = publication["encoded_fields"], publication["token"]
    if token == "30d274d2" and 6 in fields.get(3, {}):
        tables["world_equipment"] = fields[3][6]
    elif token == "eb4b8439":
        if 1 in fields.get(3, {}):
            tables["selected_references"] = fields[3][1]
        if 5 in fields:
            tables["selected_equipment"] = fields[5]
    elif token == "b5df2907" and 1 in fields.get(6, {}):
        tables["account_references"] = fields[6][1]


def main():
    data = TRACE.read_bytes()
    definitions = json.loads(SCHEMA.read_text())
    frames = [row for row in (json.loads(line) for line in data.splitlines()) if row.get("conn_index") == 11]
    by_order = {row["frame_order"]: row for row in frames}
    native = {row["frame_order"]: publications(row, definitions) for row in frames
              if row.get("id") == 123 and row.get("direction") == "server_to_client"}
    records = []
    for name, order in ACTIONS:
        request = by_order[order]
        payload = bytes.fromhex(request["payload_hex"])
        if len(payload) != 19 or payload[:2] != b"\x01\x95":
            raise SystemExit("exact original vault request required")
        completions = [row for row in frames if row.get("id") == 11 and row.get("direction") == "server_to_client"
                       and row["frame_order"] > order and row["context"] == request["context"]]
        if len(completions) != 1:
            raise SystemExit("one exact native response required")
        completion = completions[0]
        before, after, writes = {}, {}, []
        for number, pubs in native.items():
            if number < order:
                for publication in pubs:
                    update_tables(before, publication)
            elif number < completion["frame_order"]:
                writes.extend(pubs)
        after = copy.deepcopy(before)
        for publication in writes:
            update_tables(after, publication)
        records.append({"name": name, "request": request, "response": completion,
                        "operation": f"{int.from_bytes(payload[2:4], 'big'):04x}", "item_key": payload[4:12].hex(),
                        "raw_kind": int.from_bytes(payload[12:14], "big"),
                        "amount": int.from_bytes(payload[14:18], "big") - 0x80000000, "tail": payload[18],
                        "publications": writes, "before_tables": before, "after_tables": after,
                        "table_changes": {key: differences(before[key], after[key]) for key in before}})
    pairs = []
    for name, item in (("primary", "60000019d4579372"), ("chest", "60000019d42416a6")):
        snapshots = [json.loads((CASE / f"{name}-{leg}.json").read_text()) for leg in ("A", "B", "A2")]
        states = [snapshot["state"] for snapshot in snapshots]
        clean = [normalized_state(state) for state in states]
        pairs.append({"name": name, "item_key": item,
                      "snapshots": [{"path": f"cases/{CASE.name}/{name}-{leg}.json", "sha256": digest((CASE / f"{name}-{leg}.json").read_bytes()),
                                     "state_sha256": snapshot["state_sha256"]} for leg, snapshot in zip(("A", "B", "A2"), snapshots)],
                      "keyed_non_timestamp_A_to_B": differences(clean[0], clean[1]),
                      "keyed_non_timestamp_A_to_A2": differences(clean[0], clean[2]),
                      "item_rows": [next(row for row in state["items"] if row["id"] == item) for state in states],
                      "equipment_exact_held": states[0]["character_equipment"] == states[1]["character_equipment"] == states[2]["character_equipment"],
                      "talents_exact_held": states[0]["item_talent_state"] == states[1]["item_talent_state"] == states[2]["item_talent_state"]})
    screens = []
    for path in sorted(Path("/run/evidence/client").glob("*")):
        prefix = path.name.split("-", 1)[0].split(".", 1)[0]
        if prefix.isdigit() and 779 <= int(prefix) <= 861:
            candidates = path.rglob("*.png") if path.is_dir() else [path]
            for image in candidates:
                if image.suffix == ".png":
                    screens.append({"path": "client/" + str(image.relative_to("/run/evidence/client")), "sha256": digest(image.read_bytes())})
    connection = sqlite3.connect("file:/run/server/server.sqlite?mode=ro", uri=True)
    profile = connection.execute("SELECT progression_json FROM characters WHERE id='titan-light8'").fetchone()[0]
    connection.close()
    record = {"method": "Original native requests/responses and actual pre-success writes, keyed DB comparisons retaining source/order changes",
              "frozen_trace": {"path": str(TRACE), "bytes": len(data), "sha256": digest(data)},
              "schema_sha256": digest(SCHEMA.read_bytes()), "actions": records, "pairs": pairs,
              "screenshots": screens, "final_profile_sha256": digest(profile.encode())}
    with (CASE / "vault-evidence.json").open("x") as stream:
        stream.write(json.dumps(record, indent=2) + "\n")
    summary = {"frozen_trace": record["frozen_trace"], "pngs": len(screens), "profile_sha256": record["final_profile_sha256"],
               "actions": [{key: action[key] for key in ("name", "operation", "item_key", "raw_kind", "amount", "tail", "table_changes")} |
                           {"request": action["request"]["frame_order"], "response": action["response"]["frame_order"],
                            "publication_frames": sorted({publication["frame_order"] for publication in action["publications"]})} for action in records],
               "pairs": pairs}
    with (CASE / "vault-summary.json").open("x") as stream:
        stream.write(json.dumps(summary, indent=2) + "\n")
    print(json.dumps({"actions": len(records), "pairs": len(pairs), "pngs": len(screens), "frozen_trace": record["frozen_trace"]}))


if __name__ == "__main__":
    main()
