#!/usr/bin/env python3
"""Bind native tooltip observations to exact installed item references."""

import hashlib
import json
from pathlib import Path

from collect_scalar_case import differences
from inspect_equip_trace import Reader, children, decode


CASE = Path("/run/evidence/cases/eq-type-labels-001")
TRACE = Path("/run/evidence/server/variant2-run002-traces/decrypted_bap.jsonl")
SOURCE = Path("/run/lock-source")
KEYS = {
    "60000019d4484597": 36375,
    "60000019d4579372": 36366,
    "60000019d457b335": 36372,
    "60000019d457b336": 34841,
    "60000019d457a789": 32979,
}
SCREENS = [
    "353-type-labels-primary-hover/002-wait.png",
    "354-type-labels-Trax-hover/002-wait.png",
    "355-type-labels-Trax-hover/002-wait.png",
    "356-type-labels-Suros-hover/002-wait.png",
    "357-type-labels-Suros-details/002-wait.png",
    "359-type-labels-Marshal-control/002-wait.png",
    "360-type-labels-armor-hover/002-wait.png",
    "361-type-labels-chest-hover/002-wait.png",
]
EXPECTED_GRANTS = 2
CONN_INDEX = 2
OUTPUT_NAME = "type-evidence.json"
LIMITS = [
    "Definitions co-vary; no independent ItemType, ItemSubType or TierType wire scalar is asserted.",
    "The native SUROS tooltip is gold and prints faint Exotic text; its detail view has gold accents.",
    "Fixture grants are unearned prerequisites. No equip, firing, damage or exotic-uniqueness policy claim.",
]


def main():
    frozen = CASE / "frozen-bap.jsonl"
    if not frozen.exists():
        data = TRACE.read_bytes()
        with frozen.open("xb") as stream:
            stream.write(data[:data.rfind(b"\n") + 1])
    data = frozen.read_bytes()
    schema_path = SOURCE / "internal/bapwire/schema.json"
    schema = json.loads(schema_path.read_text())
    receipts = [json.loads(p.read_text()) for p in sorted(CASE.glob("*-receipt.json"))]
    grants = [r for r in receipts if r.get("status") == "written"]
    if len(grants) != EXPECTED_GRANTS or any(not r["result"].get("whole_inventory_write_completed") for r in grants):
        raise SystemExit("all successful disclosed prerequisite grants required")
    start = max(r["finished_unix_milli"] for r in grants)
    publications = []
    last_references = {}
    runtime = {}
    for line in data.splitlines():
        frame = json.loads(line)
        if frame.get("conn_index") != CONN_INDEX or frame.get("direction") != "server_to_client" or frame.get("id") != 123:
            continue
        for parent_type, parent_key, sequence, flags, token, key, body in children(bytes.fromhex(frame["payload_hex"])):
            if not body:
                continue
            metadata = {"frame_order": frame["frame_order"], "frame_ts": frame["frame_ts"],
                        "context": frame["context"], "parent_type": parent_type,
                        "parent_key": f"{parent_key:016x}", "sequence": sequence, "flags": flags,
                        "token": f"{token:08x}", "key": f"{key:016x}",
                        "body_sha256": hashlib.sha256(body).hexdigest()}
            if token == 0xEB4B8439:
                reader = Reader(body)
                fields = decode(reader, schema, 0x80801714)
                references = fields.get(3, {}).get(1)
                if references is None:
                    continue
                matches = []
                for slot, wrapper in enumerate(references):
                    reference = wrapper.get(0, {})
                    key_hex = f"{reference.get(1, 0):016x}"
                    if key_hex not in KEYS:
                        continue
                    if reference.get(0) != KEYS[key_hex]:
                        raise SystemExit("exact installed kind/reference identity mismatch")
                    match = {"slot": slot, "runtime_key": key_hex, "encoded_fields": reference}
                    matches.append(match)
                    last_references[key_hex] = dict(metadata, reference=match)
                if matches and start - 1000 <= frame["frame_ts"] * 1000 <= start + 1000:
                    publications.append(dict(metadata, bits_consumed=reader.position,
                                             body_bits=len(body) * 8, references=matches))
            elif token == 0x0EB6AC38 and f"{key:016x}" in KEYS:
                reader = Reader(body)
                fields = decode(reader, schema, 0x80801732)
                if all(index in fields.get(2, {}) for index in (0, 1, 2)):
                    runtime[f"{key:016x}"] = dict(metadata, encoded_fields=fields,
                        bits_consumed=reader.position, body_bits=len(body) * 8)
    if set(last_references) != set(KEYS) or set(runtime) != set(KEYS):
        raise SystemExit("each observed item needs an original reference and full runtime publication")
    catalog_path = SOURCE / "v2/internal/investment/api_items.json"
    catalog = json.loads(catalog_path.read_text())["items"]
    definitions = [d for d in catalog if d["rawBAPKind"] in KEYS.values()]
    if len(definitions) != len(KEYS):
        raise SystemExit("exact catalog identity required for all examples")
    selected_fields = ["itemHash", "itemName", "itemTypeName", "bucketTypeHash", "classType",
                       "tierType", "itemType", "itemSubType", "talentGridHash", "rawBAPKind"]
    states = [json.loads((CASE / name).read_text()) for name in ("A.json", "A2.json")]
    record = {
        "method": "Observational installed-definition association using native tooltips, original reference/runtime publications and held DB snapshots.",
        "frozen_trace": {"path": str(frozen), "bytes": len(data), "sha256": hashlib.sha256(data).hexdigest()},
        "schema_sha256": hashlib.sha256(schema_path.read_bytes()).hexdigest(),
        "catalog_sha256": hashlib.sha256(catalog_path.read_bytes()).hexdigest(),
        "definitions": [{k: d.get(k) for k in selected_fields} for d in definitions],
        "prerequisite_receipts": grants,
        "near_grant_reference_publications": publications,
        "last_exact_references": last_references,
        "last_full_runtime_publications": runtime,
        "database_A_to_A2": differences(states[0]["state"], states[1]["state"]),
        "database_A_equals_A2": states[0]["state"] == states[1]["state"],
        "state_sha256": states[0]["state_sha256"],
        "screenshots": [{"path": "client/" + name,
            "sha256": hashlib.sha256((Path("/run/evidence/client") / name).read_bytes()).hexdigest()} for name in SCREENS],
        "limits": LIMITS,
    }
    output = CASE / OUTPUT_NAME
    with output.open("x") as stream:
        stream.write(json.dumps(record, indent=2) + "\n")
    print(json.dumps({"output": str(output), "frozen_trace": record["frozen_trace"],
                      "database_A_equals_A2": record["database_A_equals_A2"],
                      "references": {k: {"frame": v["frame_order"], "reference": v["reference"]} for k, v in last_references.items()},
                      "screenshots": record["screenshots"]}, indent=2))


if __name__ == "__main__":
    main()
