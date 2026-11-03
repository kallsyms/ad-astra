#!/usr/bin/env python3
"""Minimize the real pickup publication without exporting account credentials."""
import json
from pathlib import Path
import decode_creation003 as common


def main():
    source = common.REPO / ".d1/runlogs/power-origin001"
    row = json.loads((source / "selected-native009.jsonl").read_text())
    stored = json.loads((source / "db-state009.json").read_text())
    grant = json.loads((source / "grant-evidence009.json").read_text())
    assert grant["grant_verified"] and grant["weapon_key"] == stored["key"]
    assert stored["power_level"] == 5 and stored["container"] == "equipped" and stored["bucket"] == "primary"
    key = int(stored["key"], 16)
    image = common.ElfImageClient(common.REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf", 0x10000)
    assert common.sha(image.data) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    decoder = common.NativeSchemaReader(image)
    retail = json.loads((common.REPO / "v2/internal/bap/testdata/guardian-first-weapon-retail.json").read_text())
    expected = bytes.fromhex(retail["body_hex"])
    assert common.sha(expected) == retail["body_sha256"]
    native, references, equipment = [], [], []
    for parent in common.parse_bap7b_payload(row, bytes.fromhex(row["payload_hex"])):
        assert parent.parent_type == 4 and parent.parent_key == 0x4000000007bad13f
        for child in parent.children:
            if child.token not in (0x0eb6ac38, 0xeb4b8439):
                continue
            reader = common.Reader(child.payload)
            schema = 0x80801732 if child.token == 0x0eb6ac38 else 0x80801714
            fields = decoder.read(reader, schema)
            consumed = reader.nbit
            padding = len(child.payload) * 8 - consumed
            assert 0 <= padding <= 7 and reader.u(padding) == 0
            if child.token == 0x0eb6ac38 and child.key == key:
                levels = [value["value"] - bias for value, bias in zip(
                    fields[2]["value"], [0x80000000, 0x80000000, 0x8000])]
                assert levels == [1, 1, 0] and fields[3]["value"] == 36366
                shift = len(child.payload) * 8 - 65
                mask = ((1 << 64) - 1) << shift
                normalized = ((int.from_bytes(child.payload, "big") & ~mask)
                              | 0x60000019d4579372 << shift).to_bytes(len(child.payload), "big")
                assert normalized == expected
                native.append(dict(body_hex=child.payload.hex(), body_sha256=common.sha(child.payload),
                                   body_bytes=len(child.payload), consumed_bits=consumed,
                                   zero_padding_bits=padding, levels=levels,
                                   identity_normalized_complete_body_equals_retail=True))
            if child.token != 0xeb4b8439 or child.key != 0x200000000ef35ec8:
                continue
            if fields[3]["present"]:
                table = fields[3]["value"][1]["value"]
                assert len(table) == 320
                for slot, entry in enumerate(table):
                    if not entry[0]["present"]:
                        continue
                    values = [field["value"] for field in entry[0]["value"]]
                    if values[1] == key:
                        assert values[0] == 36366 and values[2] - 0x80000000 == 1
                        references.append(dict(slot=slot, five_wire_fields=values))
            if fields[5]["present"]:
                values = [entry[0]["value"] for entry in fields[5]["value"]]
                assert len(values) == 20 and values[6] == key
                equipment.append(dict(slot=6, key=f"{key:016x}"))
    assert len(native) == len(references) == len(equipment) == 1
    result = dict(id="actual-fresh-Guardian-creation009", pickup=grant["pickup_incidents"],
                  publication={name: row[name] for name in ("frame_order", "conn_index", "context", "frame_ts")},
                  key=f"{key:016x}", raw_kind=36366, public_hash=481987224,
                  stored_power=5, saved_native_levels=[stored["talents"][name]
                      for name in ("itemLevel", "requiredLevel", "qualityLevel")],
                  native=native[0], reference=references[0], equipment=equipment[0],
                  retail_source=retail["source"], retail_frame=retail["frame"],
                  whole_publication_sha256=common.sha(bytes.fromhex(row["payload_hex"])),
                  canonical_decoder_patch_manifest="progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json",
                  limits=["No whole-mission completion, generic item formula or earned reward beyond this normal pickup",
                          "Primary discovery remains false; menu lock is a separate observed defect",
                          "No tooltip Attack observation while Primary remains locked"])
    (Path(__file__).parent / "native-proof009.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"pickup_frame": result["pickup"][0]["frame"], "publication_frame": row["frame_order"],
                      "native_levels": native[0]["levels"], "stored_power": 5, "complete_retail_match": True}))


if __name__ == "__main__":
    main()
