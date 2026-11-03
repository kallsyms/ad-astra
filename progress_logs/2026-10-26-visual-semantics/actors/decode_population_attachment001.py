#!/usr/bin/env python3
"""Decode complete actual population records against pristine native F1."""

import argparse
import hashlib
import json
from pathlib import Path
import sys


def field(fields, offset):
    matches = [row for row in fields if row["offset"] == offset]
    assert len(matches) == 1 and matches[0]["present"]
    return matches[0]["value"]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("records", "plan", "tools", "elf", "output"):
        parser.add_argument("--" + name, type=Path, required=True)
    args = parser.parse_args()
    sys.path.insert(0, str(args.tools))
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits

    sha = lambda path: hashlib.sha256(path.read_bytes()).hexdigest()
    assert sha(args.elf) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    plan = json.loads(args.plan.read_text())
    sources = {row["symbol"]: row["source_id"] for row in plan["rows"]
               if row["group"] == "attachment" and row["symbol"] != "SquadInitialState.ObjectiveAttachment"}
    assert len(sources) == 19
    records = [json.loads(line) for line in args.records.read_text().splitlines()]
    assert {row["label"] for row in records} == set(sources)
    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    decoded, counts = [], dict.fromkeys(sources, 0)
    for row in records:
        assert row["schema"] == "8080071e"
        definition = row["registered_definition"]
        objective = row["registered_objective"]
        state = row["state"]
        assert definition["auth_schema"] == "8080071e" and definition["variant"] == 1
        assert definition["name"] == row["name"] and int(definition["key"], 16) == row["registry"]
        assert objective["variant"] == 3
        assert int(objective["key"], 16) == state["AIObjective"]["Registry"]
        assert objective["index"] == state["AIObjective"]["Index"]
        raw = bytes.fromhex(row["record_hex"])
        bits = Bits(raw)
        assert bits.u(1) == row["restart"] and bits.u(1) == 1
        authority = native.read(bits, 0x8080071E)
        assert bits.u(1) == 0  # Sensed state was not synthesized.
        assert bits.pos == row["record_bits"]
        padding = len(raw) * 8 - bits.pos
        assert 0 <= padding <= 7 and bits.u(padding) == 0
        selector = field(authority, "68") - 1
        attachment = field(authority, "6c") - 1
        assert selector == row["source_route"]["selector"] == state["Unknown68"]
        assert attachment == row["source_route"]["attachment"] == state["ObjectiveAttachment"]
        reference = field(authority, "0")
        assert field(reference, "0") == state["AIObjective"]["Registry"]
        assert field(reference, "4") - 1 == state["AIObjective"]["Family"] == 3
        assert field(reference, "6") - 0x8000 == state["AIObjective"]["Index"]
        counts[row["label"]] += 1
        decoded.append({"source_id": sources[row["label"]], "label": row["label"],
                        "name": row["name"], "catalog": row["catalog"], "scene_index": row["scene_index"],
                        "selector": selector, "attachment": attachment,
                        "record_bits": row["record_bits"], "zero_padding_bits": padding,
                        "native_authority": authority})
    result = {"status": "complete_native_decode_of_19_population_wrapper_entrypoints",
              "record_count": len(decoded), "source_count": len(counts), "records_per_source": counts,
              "elf_sha256": sha(args.elf), "records_sha256": sha(args.records),
              "decoded": decoded,
              "limits": ["Builder data flow and encoding only; no native client executed.",
                         "Selector+68 and attachment+6c remain separate.",
                         "No authored policy-row meaning, actor routing, count, Enabled or lifetime effect is accepted.",
                         "The primary SquadSensorState.ObjectiveAttachment consumer remains unverified."]}
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"status": result["status"], "records": len(decoded), "sources": len(counts)}))


if __name__ == "__main__":
    main()
