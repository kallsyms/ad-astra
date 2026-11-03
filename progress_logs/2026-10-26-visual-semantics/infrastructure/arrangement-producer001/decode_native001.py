#!/usr/bin/env python3
"""Independently decode twelve complete current equipment writer bodies."""
import hashlib
import json
from pathlib import Path
import sys

REPO = Path(__file__).resolve().parents[4]
OWN = Path(__file__).resolve().parent
sys.path.insert(0, str(REPO / "tools"))
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def main():
    source = OWN / "producer-output001.json"
    document = json.loads(source.read_text())
    assert document["passed"] and len(document["records"]) == 4
    native = NativeSchemaReader(ElfImageClient(REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf", 0x10000))
    output = []
    source_only_defaults = []
    for record in document["records"]:
        fixture = record["fixture"]
        assert record["definition"]["visualDefinition"]["arrangements"] == [
            {"classHash": 0, "gearArtArrangementIndex": fixture["arrangement"]}]
        target_key = int(fixture["key"], 16)
        for body in record["bodies"]:
            raw = bytes.fromhex(body["body_hex"])
            reader = Bits(raw)
            if body["prefix_bits"]:
                assert body["context"] == "roster-equipment-field"
                assert body["prefix_bits"] == 1 and reader.u(1) == 1
            fields = native.read(reader, int(body["schema"], 16))
            consumed = reader.pos
            padding = len(raw) * 8 - consumed
            assert 0 <= padding <= 7 and reader.u(padding) == 0
            if "bits" in body:
                assert consumed == body["bits"]
            if body["context"] == "standalone8080183c":
                selected = fields
            else:
                array = fields if body["context"] == "roster-equipment-field" else fields[3]["value"][6]["value"]
                assert len(array) == 20
                selected = array[fixture["slot"]][0]["value"]
                if body["context"] == "roster-equipment-field":
                    default = array[10][0]["value"]
                    assert [default[i]["value"] for i in range(4)] == [0, 0x8dc9, 0x8000 + 41, 0x7fff]
                    source_only_defaults.append({"record": fixture["name"], "slot": 10,
                        "raw_kind": 0x8dc9, "key": 0, "pattern": 41, "arrangement": -1,
                        "scope": "Generated empty/default S-10 roster context, not an owned selection or a new visual witness."})
                keyed = [index for index, row in enumerate(array)
                         if row[0]["value"][0]["value"] == target_key]
                assert keyed == [fixture["slot"]]
            assert all(field["present"] for field in selected[:4])
            decoded = {"key": f'{selected[0]["value"]:016x}',
                       "raw_kind": selected[1]["value"],
                       "pattern": selected[2]["value"] - 0x8000,
                       "arrangement": selected[3]["value"] - 0x8000}
            assert decoded == {"key": fixture["key"], "raw_kind": fixture["raw_kind"],
                               "pattern": fixture["pattern"], "arrangement": fixture["arrangement"]}
            output.append({"name": fixture["name"], "prior_root_review": fixture["root_review"],
                           "context": body["context"], "schema": body["schema"],
                           "body_bytes": len(raw), "body_sha256": hashlib.sha256(raw).hexdigest(),
                           "consumed_bits": consumed, "zero_padding_bits": padding,
                           "decoded": decoded})
    result = {"passed": True, "complete_native_bodies": len(output), "records": output,
              "elf_existing_pin": "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8",
              "patch_manifest": "progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json",
              "input_sha256": hashlib.sha256(source.read_bytes()).hexdigest(),
              "source_only_default_fallbacks": source_only_defaults,
              "scope": "Independent complete descriptor decoding of actual offline writers only. Native application/visible context remains the original79/102 evidence, with original coeffects and refresh limits."}
    (OWN / "native-decode001.json").write_text(json.dumps(result, indent=2) + "\n")
    print("PASS: twelve complete native equipment bodies and exact retained tuples")


if __name__ == "__main__":
    main()
