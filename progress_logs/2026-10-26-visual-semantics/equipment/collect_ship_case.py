#!/usr/bin/env python3
"""Freeze native ship equip publications alongside exact inventory snapshots."""

import hashlib
import json
from pathlib import Path

from collect_scalar_case import differences
from inspect_equip_trace import Reader, children, decode


CASE = Path("/run/evidence/cases/eq-ship-002")
TRACE = Path("/run/evidence/server/variant2-run002-traces/decrypted_bap.jsonl")
SCHEMA = Path("/run/lock-source/internal/bapwire/schema.json")


def main():
    frozen = CASE / "frozen-bap.jsonl"
    if not frozen.exists():
        data = TRACE.read_bytes()
        frozen.write_bytes(data[:data.rfind(b"\n") + 1])
    data = frozen.read_bytes()
    definitions = json.loads(SCHEMA.read_text())
    roster_schema = CASE / "roster-native-schema.json"
    additional = json.loads(roster_schema.read_text())
    for handle, definition in additional.items():
        if handle in definitions and definitions[handle] != definition:
            raise SystemExit("ELF roster descriptor conflicts with the pinned native schema")
    definitions.update(additional)
    frames = [json.loads(line) for line in data.splitlines() if json.loads(line).get("conn_index") == 2]
    baseline_world = None
    for frame in frames:
        if frame.get("frame_order", 999999) >= 3078 or frame.get("id") != 123 or frame.get("direction") != "server_to_client":
            continue
        for _, _, _, _, token, _, body in children(bytes.fromhex(frame["payload_hex"])):
            if token != 0x30D274D2 or not body:
                continue
            reader = Reader(body)
            fields = decode(reader, definitions, 0x808017FD)
            if 6 in fields.get(3, {}):
                baseline_world = {"frame_order": frame["frame_order"], "body_sha256": hashlib.sha256(body).hexdigest(), "encoded_fields": fields}
    if baseline_world is None:
        raise SystemExit("full native world baseline required")
    actions = []
    for requested_key in ("60000019d457b334", "60000019d4579597"):
        requests = [f for f in frames if f.get("direction") == "client_to_server" and
                    f.get("id") == 10 and f.get("payload_hex", "").startswith("0193" + requested_key)]
        if len(requests) != 1:
            raise SystemExit("one exact native equip request required for each shader")
        request = requests[0]
        completions = [f for f in frames if f.get("direction") == "server_to_client" and
                       f.get("id") == 11 and f.get("context") == request["context"] and
                       f["frame_order"] > request["frame_order"]]
        if len(completions) != 1:
            raise SystemExit("one exact native completion required")
        action = {"request": request, "completion": completions[0], "publications": []}
        for frame in frames:
            if "frame_order" not in frame:
                continue
            if not request["frame_order"] < frame["frame_order"] < completions[0]["frame_order"]:
                continue
            if frame.get("id") != 123 or frame.get("direction") != "server_to_client":
                continue
            for parent_type, parent_key, sequence, flags, token, key, body in children(bytes.fromhex(frame["payload_hex"])):
                if token not in (0xEB4B8439, 0x30D274D2) or not body:
                    continue
                reader = Reader(body)
                fields = decode(reader, definitions, 0x80801714 if token == 0xEB4B8439 else 0x808017FD)
                action["publications"].append({"frame_order": frame["frame_order"], "context": frame["context"],
                    "parent_type": parent_type, "parent_key": f"{parent_key:016x}", "sequence": sequence,
                    "flags": flags, "token": f"{token:08x}", "key": f"{key:016x}",
                    "body_sha256": hashlib.sha256(body).hexdigest(), "bits_consumed": reader.position,
                    "body_bits": len(body) * 8, "encoded_fields": fields})
        actions.append(action)
    states = [json.loads((CASE / name).read_text())["state"] for name in ("A.json", "B.json", "A2.json")]
    screens = ["309-client152775-Mars-dismiss/002-wait.png", "312-Arcadia-equipped-hover/002-wait.png",
               "313-Kestrel-carried-hover/002-wait.png", "315-Kestrel-B-Orbit/002-wait.png",
               "318-Kestrel-equipped-hover/002-wait.png", "319-Kestrel-native-Preview/002-wait.png",
               "333-Kestrel-reselect-Mars-dismiss/002-wait.png", "337-Arcadia-carried-hover/002-wait.png",
               "339-Arcadia-A2-Orbit-before-reselect/002-wait.png", "351-Arcadia-A2-Orbit-after-reselection/002-wait.png"]
    record = {"method": "Original native equip requests, exact success contexts, schema publications, read-only DB snapshots and original PNGs",
        "frozen_trace": {"path": str(frozen), "bytes": len(data), "sha256": hashlib.sha256(data).hexdigest()},
        "schema_sha256": hashlib.sha256(SCHEMA.read_bytes()).hexdigest(), "actions": actions,
        "database_A_to_B": differences(states[0], states[1]), "database_A_to_A2": differences(states[0], states[2]),
        "screenshots": [{"path": "client/" + name, "sha256": hashlib.sha256((Path("/run/evidence/client") / name).read_bytes()).hexdigest()} for name in screens]}
    worlds = [next(p for p in a["publications"] if p["token"] == "30d274d2") for a in actions]
    record["baseline_world"] = baseline_world
    record["native_world_A_to_B"] = differences(baseline_world["encoded_fields"], worlds[0]["encoded_fields"])
    record["native_world_A_equals_A2"] = baseline_world["body_sha256"] == worlds[1]["body_sha256"]
    equipment = [baseline_world["encoded_fields"][3][6]] + [w["encoded_fields"][3][6] for w in worlds]
    record["native_equipment_A_to_B"] = differences(equipment[0], equipment[1])
    record["native_equipment_A_equals_A2"] = equipment[0] == equipment[2]
    cards = []
    for frame in frames:
        payload = bytes.fromhex(frame.get("payload_hex", ""))
        if frame.get("id") != 11 or frame.get("direction") != "server_to_client" or not payload.startswith(bytes.fromhex("00c800ce")):
            continue
        envelope = Reader(payload)
        if envelope.uint(16) != 200 or envelope.uint(16) != 206 or envelope.uint(5) != 3:
            raise SystemExit("invalid native roster envelope")
        length = envelope.uint(16)
        resource = bytes(envelope.uint(8) for _ in range(length))
        if envelope.uint(3) != 0:
            raise SystemExit("invalid native roster padding")
        for parent_type, parent_key, sequence, flags, token, key, body in children(resource):
            if parent_type != 3 or token != 0x7D473C17 or key != 0x200000000EF35EC8:
                continue
            reader = Reader(body)
            fields = decode(reader, definitions, 0x80801954)
            cards.append({"frame_order": frame["frame_order"], "context": frame["context"],
                "parent_type": parent_type, "parent_key": f"{parent_key:016x}", "sequence": sequence,
                "flags": flags, "token": f"{token:08x}", "key": f"{key:016x}",
                "body_bytes": len(body), "body_sha256": hashlib.sha256(body).hexdigest(),
                "encoded_fields": fields, "ship_slot9": fields[4][6][9]})
    first, second = [a["request"]["frame_order"] for a in actions]
    phases = ([c for c in cards if c["frame_order"] < first],
              [c for c in cards if first < c["frame_order"] < second],
              [c for c in cards if c["frame_order"] > second])
    if any(not phase for phase in phases):
        raise SystemExit("original character roster card required for all three phases")
    roster = [phase[-1] for phase in phases]
    record["roster_publications"] = roster
    record["roster_schema_sha256"] = hashlib.sha256(roster_schema.read_bytes()).hexdigest()
    record["roster_A_to_B"] = differences(roster[0]["encoded_fields"], roster[1]["encoded_fields"])
    record["roster_A_equals_A2"] = roster[0]["body_sha256"] == roster[2]["body_sha256"]
    extra_states = [json.loads((CASE / name).read_text())["state"] for name in ("B-after-reselection.json", "A2-after-reselection.json")]
    record["B_inventory_held_across_reselection"] = states[1] == extra_states[0]
    record["A2_inventory_held_across_reselection"] = states[2] == extra_states[1]
    out = CASE / "ship-evidence.json"
    out.write_text(json.dumps(record, indent=2) + "\n")
    print(json.dumps({"output": str(out), "frozen_trace": record["frozen_trace"],
        "actions": [{"request_frame": a["request"]["frame_order"], "context": a["request"]["context"], "completion": a["completion"],
                     "publications": [{k:v for k,v in p.items() if k != "encoded_fields"} for p in a["publications"]]} for a in actions],
        "database_A_to_B": record["database_A_to_B"], "database_A_to_A2": record["database_A_to_A2"], "screenshots": record["screenshots"]}, indent=2))


if __name__ == "__main__":
    main()
