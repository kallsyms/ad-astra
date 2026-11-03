#!/usr/bin/env python3
"""Freeze a native account currency balance A/B/A with exact DB snapshots."""

import hashlib
import json
from pathlib import Path

from collect_scalar_case import differences
from inspect_equip_trace import Reader, children, decode


CASE = Path("/run/evidence/cases/eq-currency-hash-002")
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
    publications = []
    for name in ("currency-hash-A-publish", "currency-hash-B-publish", "currency-hash-A2-publish"):
        receipt = json.loads((CASE / (name + "-receipt.json")).read_text())
        if receipt["status"] != "written" or not receipt["result"]["whole_inventory_write_completed"]:
            raise SystemExit("successful whole native publication required")
        found = []
        for frame in frames:
            if frame.get("id") != 123 or frame.get("direction") != "server_to_client":
                continue
            if not receipt["started_unix_milli"] - 5 <= frame["frame_ts"] * 1000 <= receipt["finished_unix_milli"] + 5:
                continue
            for parent_type, parent_key, sequence, flags, token, key, body in children(bytes.fromhex(frame["payload_hex"])):
                if token != 0xB5DF2907 or not body:
                    continue
                reader = Reader(body)
                fields = decode(reader, definitions, 0x808018C7)
                if 6 not in fields:
                    continue
                found.append({"frame_order": frame["frame_order"], "context": frame["context"],
                    "parent_type": parent_type, "parent_key": f"{parent_key:016x}", "sequence": sequence,
                    "flags": flags, "token": f"{token:08x}", "key": f"{key:016x}",
                    "body_sha256": hashlib.sha256(body).hexdigest(), "encoded_fields": fields,
                    "bits_consumed": reader.position, "body_bits": len(body) * 8})
        if len(found) != 1:
            raise SystemExit(f"one account body required, got {len(found)}")
        row = found[0]
        row["case_id"] = name
        row["receipt"] = receipt
        if publications:
            row["changes_from_previous"] = differences(publications[-1]["encoded_fields"], row["encoded_fields"])
        publications.append(row)
    states = [json.loads((CASE / name).read_text())["state"] for name in ("A.json", "B.json", "A2.json")]
    screens = ["267-currency-hash-A-inventory/002-wait.png", "268-currency-hash-B-Marks50.png", "269-currency-hash-B-settled.png", "273-currency-hash-A2-inventory/002-wait.png"]
    record = {"method": "Successful typed native publication intervals, original account-schema bodies and read-only DB snapshots",
        "frozen_trace": {"path": str(frozen), "bytes": len(data), "sha256": hashlib.sha256(data).hexdigest()},
        "schema_sha256": hashlib.sha256(SCHEMA.read_bytes()).hexdigest(), "publications": publications,
        "native_A_equals_A2": publications[0]["body_sha256"] == publications[2]["body_sha256"],
        "database_A_to_B": differences(states[0], states[1]), "database_A_to_A2": differences(states[0], states[2]),
        "screenshots": [{"path": "client/" + p, "sha256": hashlib.sha256((Path("/run/evidence/client") / p).read_bytes()).hexdigest()} for p in screens]}
    (CASE / "currency-evidence.json").write_text(json.dumps(record, indent=2) + "\n")
    print(json.dumps({k:v for k,v in record.items() if k != "publications"} | {"publications": [{k:v for k,v in r.items() if k not in ("receipt", "encoded_fields")} for r in publications]}, indent=2))


if __name__ == "__main__":
    main()
