#!/usr/bin/env python3
"""Inspect one public channel-hash route in already-executed ship bodies."""
import hashlib
import json
from pathlib import Path
import sys

REPO = Path(__file__).resolve().parents[4]
OWN = Path(__file__).resolve().parent
BASE = OWN.parents[1]
sys.path.insert(0, str(REPO / "tools"))
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def dye_pairs(fields):
    assert fields[5]["present"]
    rows = fields[5]["value"]
    assert len(rows) == 6
    output = []
    for row in rows:
        pair = row[0]["value"]
        assert len(pair) == 2 and all(field["present"] for field in pair)
        output.append({"channel": pair[0]["value"] - 128,
                       "color": pair[1]["value"] - 32768})
    return output


def main():
    producer = BASE / "infrastructure/arrangement-producer001/producer-output001.json"
    document = json.loads(producer.read_text())
    accepted = json.loads((BASE / "equipment/eq-ship-002-result.json").read_text())
    catalog = json.loads((REPO / "v2/internal/investment/customization.json").read_text())
    native = NativeSchemaReader(ElfImageClient(REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf", 0x10000))
    records = []
    for record in document["records"]:
        fixture = record["fixture"]
        if fixture["root_review"] != 79:
            continue
        definitions = record["definition"]["visualDefinition"]
        assert not definitions["defaultDyes"] and not definitions["customDyes"]
        assert len(definitions["lockedDyes"]) == 1
        dye = definitions["lockedDyes"][0]
        channel = catalog["channels"].index(dye["channelHash"])
        color = catalog["colors"].index(dye["dyeHash"])
        assert dye["channelHash"] == 284967655 and channel == 10
        assert record["producer"]["dyes"] == [{"channel": channel, "color": color}]
        expected = [{"channel": channel, "color": color}] + [{"channel": -1, "color": -1}] * 5
        bodies = []
        for body in record["bodies"]:
            raw = bytes.fromhex(body["body_hex"])
            reader = Bits(raw)
            if body["prefix_bits"]:
                assert body["prefix_bits"] == 1 and reader.u(1) == 1
            decoded = native.read(reader, int(body["schema"], 16))
            padding = len(raw) * 8 - reader.pos
            assert 0 <= padding <= 7 and reader.u(padding) == 0
            if body["context"] == "standalone8080183c":
                selected = decoded
            else:
                array = decoded if body["context"] == "roster-equipment-field" else decoded[3]["value"][6]["value"]
                selected = array[9][0]["value"]
            assert dye_pairs(selected) == expected
            bodies.append({"context": body["context"], "schema": body["schema"],
                           "body_sha256": hashlib.sha256(raw).hexdigest(),
                           "dyes": expected, "zero_padding_bits": padding})
        original_rows = []
        for publication in accepted["roster_publications"]:
            slot = publication["ship_slot9"]["0"]
            if slot["0"] != int(fixture["key"], 16):
                continue
            pairs = [{"channel": row["0"]["0"] - 128,
                      "color": row["0"]["1"] - 32768} for row in slot["5"]]
            assert pairs == expected
            original_rows.append({"frame_order": publication["frame_order"],
                                  "retained_original_body_sha256": publication["body_sha256"],
                                  "dyes": pairs})
        assert original_rows
        records.append({"name": fixture["name"], "key": fixture["key"],
                        "public_locked_dye": dye, "native_channel": channel,
                        "native_palette": color, "current_written_bodies": bodies,
                        "retained_actual_roster_rows": original_rows})
    assert len(records) == 2
    result = {"passed": True, "source_id": "sym_6a3413283a960f7a180714d5",
              "records": records, "new_Go_or_visual_experiment": False,
              "scope": "One held public ChannelHash→registry index→encoded native tuple route; actual visible context remains joint ship79, without channel/region/palette causality.",
              "source_inputs": {"producer": str(producer.relative_to(BASE)),
                                "producer_sha256": hashlib.sha256(producer.read_bytes()).hexdigest()},
              "elf_existing_pin": "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"}
    (OWN / "native-dyes001.json").write_text(json.dumps(result, indent=2) + "\n")
    print("PASS: public hash284967655→native channel10, six current bodies and three original roster rows")


if __name__ == "__main__":
    main()
