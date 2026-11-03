#!/usr/bin/env python3
"""Freeze native emblem equip publications alongside exact inventory snapshots."""

import hashlib
import json
from pathlib import Path

from collect_scalar_case import differences
from inspect_equip_trace import Reader, children, decode


CASE = Path("/run/evidence/cases/eq-emblem-001")
TRACE = Path("/run/evidence/server/variant2-run002-traces/decrypted_bap.jsonl")
SCHEMA = Path("/run/lock-source/internal/bapwire/schema.json")


def main():
    frozen = CASE / "frozen-bap.jsonl"
    if not frozen.exists():
        data = TRACE.read_bytes()
        frozen.write_bytes(data[:data.rfind(b"\n") + 1])
    data = frozen.read_bytes()
    definitions = json.loads(SCHEMA.read_text())
    frames = [json.loads(line) for line in data.splitlines()]
    baseline_world = None
    for frame in frames:
        if frame.get("frame_order", 999999) >= 2792 or frame.get("id") != 123 or frame.get("direction") != "server_to_client":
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
    for requested_key in ("60000019d457b333", "60000019d42416ad"):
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
    screens = ["275-emblem-A-Character-open/002-wait.png", "278-Officer-Crest-hover/002-wait.png",
               "279-Rune-carried-hover/002-wait.png", "280-Rune-native-equip/002-wait.png",
               "282-emblem-B-roster-tab/002-wait.png", "284-emblem-B-refresh-open/002-wait.png",
               "289-emblem-reversal-down-correct/002-wait.png", "290-Officer-native-reversion/002-wait.png",
               "292-emblem-A2-roster-tab/002-wait.png"]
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
    participation = []
    for order in (2178, 2802, 2854):
        found = []
        for frame in frames:
            if frame.get("frame_order") != order or frame.get("id") != 123:
                continue
            for parent_type, parent_key, sequence, flags, token, key, body in children(bytes.fromhex(frame["payload_hex"])):
                if token != 0xEB4B8439 or not body:
                    continue
                reader = Reader(body)
                fields = decode(reader, definitions, 0x80801714)
                if 7 not in fields:
                    continue
                found.append({"frame_order": order, "context": frame["context"],
                    "parent_type": parent_type, "parent_key": f"{parent_key:016x}",
                    "sequence": sequence, "flags": flags, "token": f"{token:08x}",
                    "key": f"{key:016x}", "body_bytes": len(body),
                    "body_sha256": hashlib.sha256(body).hexdigest(), "encoded_fields": fields})
        if len(found) != 1:
            raise SystemExit("one exact selected participation body required per phase")
        participation.extend(found)
    record["participation_publications"] = participation
    record["participation_A_to_B"] = differences(participation[0]["encoded_fields"], participation[1]["encoded_fields"])
    record["participation_A_equals_A2"] = participation[0]["body_sha256"] == participation[2]["body_sha256"]
    out = CASE / "emblem-evidence.json"
    out.write_text(json.dumps(record, indent=2) + "\n")
    print(json.dumps({"output": str(out), "frozen_trace": record["frozen_trace"],
        "actions": [{"request_frame": a["request"]["frame_order"], "context": a["request"]["context"], "completion": a["completion"],
                     "publications": [{k:v for k,v in p.items() if k != "encoded_fields"} for p in a["publications"]]} for a in actions],
        "database_A_to_B": record["database_A_to_B"], "database_A_to_A2": record["database_A_to_A2"], "screenshots": record["screenshots"]}, indent=2))


if __name__ == "__main__":
    main()
