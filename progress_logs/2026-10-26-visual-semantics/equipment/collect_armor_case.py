#!/usr/bin/env python3
"""Freeze original armor actions, publications, definitions and controls."""

import hashlib
import json
import sqlite3
from pathlib import Path

from collect_scalar_case import differences
from inspect_equip_trace import Reader, children, decode


ROOT = Path("/run/evidence/cases")
CASE = ROOT / "eq-armor-routing-002"
TRACE = Path("/run/evidence/server/variant2-run002-traces/decrypted_bap.jsonl")
SCHEMA = Path("/run/lock-source/internal/bapwire/schema.json")
CATALOG = Path("/run/lock-source/v2/internal/investment/api_items.json")
PAIRS = [
    ("chest", 3, "60000019d457a789", "60000019d42416a6", "eq-armor-chest-001", "A.json", "B.json", "A2.json"),
    ("gauntlets", 2, "60000019d42416a5", "60000019d457b33e", "eq-armor-routing-002", "A.json", "gauntlets-B.json", "gauntlets-A2.json"),
    ("legs", 4, "60000019d42416a7", "60000019d457b33f", "eq-armor-routing-002", "gauntlets-A2.json", "legs-B.json", "legs-A2.json"),
    ("class_item", 5, "60000019d42416a8", "60000019d457b340", "eq-armor-routing-002", "legs-A2.json", "class-B.json", "class-A2.json"),
    ("helmet", 1, "60000019d42416a4", "60000019d457b33d", "eq-armor-routing-002", "class-A2.json", "helmet-B.json", "helmet-A2.json"),
]


def publication(frame, definitions):
    result = []
    for parent, parent_key, sequence, flags, token, key, body in children(bytes.fromhex(frame["payload_hex"])):
        if token not in (0x30D274D2, 0xEB4B8439) or not body:
            continue
        reader = Reader(body)
        fields = decode(reader, definitions, 0x808017FD if token == 0x30D274D2 else 0x80801714)
        result.append({"frame_order": frame["frame_order"], "token": f"{token:08x}",
                       "parent_type": parent, "parent_key": f"{parent_key:016x}",
                       "key": f"{key:016x}", "sequence": sequence, "flags": flags,
                       "body_bytes": len(body), "body_sha256": hashlib.sha256(body).hexdigest(),
                       "encoded_fields": fields})
    return result


def main():
    frozen = CASE / "frozen-bap.jsonl"
    if not frozen.exists():
        data = TRACE.read_bytes()
        with frozen.open("xb") as stream:
            stream.write(data[:data.rfind(b"\n") + 1])
    data = frozen.read_bytes()
    frames = [json.loads(line) for line in data.splitlines() if json.loads(line).get("conn_index") == 4]
    definitions = json.loads(SCHEMA.read_text())
    native = [(f, publication(f, definitions)) for f in frames
              if f.get("id") == 123 and f.get("direction") == "server_to_client"]
    pairs = []
    used_kinds = set()
    for name, slot, original, alternate, directory, a, b, a2 in PAIRS:
        actions = []
        for requested in (alternate, original):
            matches = [f for f in frames if f.get("direction") == "client_to_server" and f.get("id") == 10
                       and f.get("payload_hex", "").startswith("0193" + requested)]
            if len(matches) != 1:
                raise SystemExit(f"one original native request required: {name} {requested}: {len(matches)}")
            request = matches[0]
            completions = [f for f in frames if f.get("direction") == "server_to_client" and f.get("id") == 11
                           and f.get("context") == request["context"] and f["frame_order"] > request["frame_order"]]
            if len(completions) != 1:
                raise SystemExit("one native success required")
            end = completions[0]["frame_order"]
            actions.append({"request": request, "completion": completions[0],
                            "publications": [p for f, ps in native if request["frame_order"] < f["frame_order"] < end for p in ps]})
        start = actions[0]["request"]["frame_order"]
        baseline = {}
        for frame, ps in native:
            if frame["frame_order"] >= start:
                continue
            for p in ps:
                fields = p["encoded_fields"]
                if p["token"] == "30d274d2" and 6 in fields.get(3, {}):
                    baseline["world"] = p
                elif p["token"] == "eb4b8439" and 5 in fields:
                    baseline["selected"] = p
        states = [json.loads((ROOT / directory / n).read_text())["state"] for n in (a, b, a2)]
        record = {"name": name, "slot": slot, "A_key": original, "B_key": alternate,
                  "snapshots": [f"{directory}/{n}" for n in (a, b, a2)], "baseline": baseline, "actions": actions,
                  "database_A_to_B": differences(states[0], states[1]),
                  "database_A_to_A2": differences(states[0], states[2])}
        for surface, token, getter in (("world", "30d274d2", lambda f: f[3][6]),
                                       ("selected", "eb4b8439", lambda f: f[5])):
            pubs = [next(p for p in action["publications"] if p["token"] == token
                         and (5 in p["encoded_fields"] if surface == "selected"
                              else 6 in p["encoded_fields"].get(3, {}))) for action in actions]
            tables = [getter(baseline[surface]["encoded_fields"])] + [getter(p["encoded_fields"]) for p in pubs]
            record[surface + "_equipment_A_to_B"] = differences(tables[0], tables[1])
            record[surface + "_equipment_A_equals_A2"] = tables[0] == tables[2]
            record[surface + "_full_body_A_equals_A2"] = baseline[surface]["body_sha256"] == pubs[1]["body_sha256"]
        for state in states:
            used_kinds.update(item["raw_bap_kind"] for item in state["items"] if item["runtime_key_hex"] in (original, alternate))
        pairs.append(record)
    catalog = json.loads(CATALOG.read_text())
    selected_definitions = [d for d in catalog["items"] if d["rawBAPKind"] in used_kinds]
    screens = []
    for folder in sorted(Path("/run/evidence/client").iterdir()):
        prefix = folder.name.split("-", 1)[0]
        if prefix.isdigit() and 510 <= int(prefix) <= 566:
            path = folder / "002-wait.png"
            if path.exists():
                screens.append({"path": "client/" + folder.name + "/002-wait.png",
                                "sha256": hashlib.sha256(path.read_bytes()).hexdigest()})
    connection = sqlite3.connect("file:/run/server/server.sqlite?mode=ro", uri=True)
    profile = connection.execute("SELECT progression_json FROM characters WHERE id=?", ("titan-light8",)).fetchone()[0]
    connection.close()
    record = {"method": "Original native requests and success contexts, full resource publications, consistent DB snapshots and untouched original PNGs",
              "frozen_trace": {"path": str(frozen), "bytes": len(data), "sha256": hashlib.sha256(data).hexdigest()},
              "schema_sha256": hashlib.sha256(SCHEMA.read_bytes()).hexdigest(),
              "catalog_sha256": hashlib.sha256(CATALOG.read_bytes()).hexdigest(),
              "pairs": pairs, "definitions": selected_definitions, "screenshots": screens,
              "final_profile_sha256": hashlib.sha256(profile.encode()).hexdigest()}
    with (CASE / "armor-evidence.json").open("x") as stream:
        stream.write(json.dumps(record, indent=2) + "\n")
    print(json.dumps({"frozen_trace": record["frozen_trace"], "screenshots": len(screens),
                      "profile": record["final_profile_sha256"], "pairs": [
                          {k: v for k, v in pair.items() if k not in ("baseline", "actions")} |
                          {"actions": [{"request": action["request"]["frame_order"],
                                        "success": action["completion"]["frame_order"],
                                        "publications": [{k: v for k, v in p.items() if k != "encoded_fields"}
                                                         for p in action["publications"]]} for action in pair["actions"]]}
                          for pair in pairs]}, indent=2))


if __name__ == "__main__":
    main()
