#!/usr/bin/env python3
"""Freeze original horn selection and native slot-15 restoration."""

import hashlib
import json
import sqlite3
from pathlib import Path

from collect_armor_case import publication
from collect_scalar_case import differences


CASE = Path("/run/evidence/cases/eq-horn-selection-001")
TRACE = Path("/run/evidence/server/variant2-run002-traces/decrypted_bap.jsonl")
SCHEMA = Path("/run/lock-source/internal/bapwire/schema.json")


def main():
    frozen = CASE / "frozen-bap.jsonl"
    if not frozen.exists():
        data = TRACE.read_bytes()
        with frozen.open("xb") as stream:
            stream.write(data[:data.rfind(b"\n") + 1])
    data = frozen.read_bytes()
    frames = [json.loads(line) for line in data.splitlines() if json.loads(line).get("conn_index") == 5]
    schema = json.loads(SCHEMA.read_text())
    native = [(f, publication(f, schema)) for f in frames
              if f.get("id") == 123 and f.get("direction") == "server_to_client"]
    baseline = {}
    for frame, pubs in native:
        if frame["frame_order"] >= 6607:
            continue
        for p in pubs:
            f = p["encoded_fields"]
            if p["token"] == "30d274d2" and 6 in f.get(3, {}):
                baseline["world"] = p
            if p["token"] == "eb4b8439" and 5 in f:
                baseline["selected"] = p
    actions = []
    for key in ("60000019d457b341", "60000019d424127f"):
        requests = [f for f in frames if f.get("id") == 10 and f.get("direction") == "client_to_server"
                    and f.get("payload_hex", "").startswith("0193" + key)]
        if len(requests) != 1:
            raise SystemExit("exact unique original horn request required")
        request = requests[0]
        completions = [f for f in frames if f.get("id") == 11 and f.get("direction") == "server_to_client"
                       and f.get("context") == request["context"] and f["frame_order"] > request["frame_order"]]
        if len(completions) != 1:
            raise SystemExit("exact unique native success required")
        actions.append({"request": request, "completion": completions[0],
                        "publications": [p for f, ps in native if request["frame_order"] < f["frame_order"] < completions[0]["frame_order"] for p in ps]})
    states = [json.loads((CASE / name).read_text())["state"] for name in ("A.json", "B.json", "A2.json")]
    record = {"baseline": baseline, "actions": actions,
              "database_A_to_B": differences(states[0], states[1]),
              "database_A_to_A2": differences(states[0], states[2]),
              "frozen_trace": {"path": str(frozen), "bytes": len(data), "sha256": hashlib.sha256(data).hexdigest()},
              "schema_sha256": hashlib.sha256(SCHEMA.read_bytes()).hexdigest()}
    for surface, token in (("world", "30d274d2"), ("selected", "eb4b8439")):
        pubs = [next(p for p in a["publications"] if p["token"] == token and
                     (5 in p["encoded_fields"] if surface == "selected" else 6 in p["encoded_fields"].get(3, {}))) for a in actions]
        all_fields = [baseline[surface]["encoded_fields"]] + [p["encoded_fields"] for p in pubs]
        tables = [f[5] if surface == "selected" else f[3][6] for f in all_fields]
        record[surface + "_equipment_A_to_B"] = differences(tables[0], tables[1])
        record[surface + "_equipment_A_equals_A2"] = tables[0] == tables[2]
        record[surface + "_full_body_A_equals_A2"] = baseline[surface]["body_sha256"] == pubs[1]["body_sha256"]
    screens = []
    for folder in sorted(Path("/run/evidence/client").iterdir()):
        prefix = folder.name.split("-", 1)[0]
        if folder.is_dir() and prefix.isdigit() and 582 <= int(prefix) <= 597:
            for path in sorted(folder.glob("*.png")):
                screens.append({"path": "client/" + folder.name + "/" + path.name,
                                "sha256": hashlib.sha256(path.read_bytes()).hexdigest()})
    record["screenshots"] = screens
    connection = sqlite3.connect("file:/run/server/server.sqlite?mode=ro", uri=True)
    profile = connection.execute("SELECT progression_json FROM characters WHERE id=?", ("titan-light8",)).fetchone()[0]
    connection.close()
    record["final_profile_sha256"] = hashlib.sha256(profile.encode()).hexdigest()
    with (CASE / "horn-evidence.json").open("x") as stream:
        stream.write(json.dumps(record, indent=2) + "\n")
    print(json.dumps({k: v for k, v in record.items() if k not in ("baseline", "actions", "screenshots")} |
                     {"screenshots": len(screens), "actions": [{"request": a["request"]["frame_order"],
                       "success": a["completion"]["frame_order"]} for a in actions]}, indent=2))


if __name__ == "__main__":
    main()
