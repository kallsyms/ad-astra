#!/usr/bin/env python3
"""Join the ordinary pickup to its sparse history and complete native item."""
import json
from pathlib import Path
import sys

OWN = Path(__file__).resolve().parent
sys.path.insert(0, str(OWN.parent / "power-origin001"))
import decode_creation003 as common


def main():
    inputs = common.REPO / ".d1/runlogs/inventory-discovery010"
    initial = json.loads((inputs / "initial-native010.jsonl").read_text())
    published = json.loads((inputs / "selected-native010.jsonl").read_text())
    stored = json.loads((inputs / "db-state010.json").read_text())
    grant = json.loads((inputs / "grant-evidence010.json").read_text())
    assert grant["grant_verified"] and grant["weapon_key"] == stored["key"]
    assert stored["power_level"] == 5 and stored["container"] == "equipped"
    assert stored["native_history"] == {"609": 1, "615": 3}
    image = common.ElfImageClient(common.REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf", 0x10000)
    assert common.sha(image.data) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    decoder = common.NativeSchemaReader(image)
    retail = json.loads((common.REPO / "v2/internal/bap/testdata/guardian-first-weapon-retail.json").read_text())
    key = int(stored["key"], 16)
    before, updates, item, membership, equipment = [], [], [], [], []
    for phase, row in [("initial", initial), ("pickup", published)]:
        for parent in common.parse_bap7b_payload(row, bytes.fromhex(row["payload_hex"])):
            assert parent.parent_type == 4 and parent.parent_key == 0x4000000007bad13f
            for child in parent.children:
                if child.token not in (0xeb4b8439, 0x0eb6ac38):
                    continue
                reader = common.Reader(child.payload)
                fields = decoder.read(reader, 0x80801714 if child.token == 0xeb4b8439 else 0x80801732)
                padding = len(child.payload) * 8 - reader.nbit
                assert 0 <= padding <= 7 and reader.u(padding) == 0
                if child.token == 0x0eb6ac38:
                    if phase == "pickup" and child.key == key:
                        levels = [field["value"] - bias for field, bias in zip(fields[2]["value"],
                                  (0x80000000, 0x80000000, 0x8000))]
                        assert levels == [1, 1, 0] and fields[3]["value"] == 36366
                        shift = len(child.payload) * 8 - 65
                        mask = ((1 << 64) - 1) << shift
                        normalized = ((int.from_bytes(child.payload, "big") & ~mask)
                                      | 0x60000019d4579372 << shift).to_bytes(len(child.payload), "big")
                        assert normalized == bytes.fromhex(retail["body_hex"])
                        item.append({"key": stored["key"], "raw_kind": 36366,
                                     "native_levels": levels, "body_sha256": common.sha(child.payload),
                                     "identity_normalized_complete_body_equals_retail": True})
                    continue
                assert child.key == 0x200000000ef35ec8
                if phase == "pickup":
                    assert not any(fields[index]["present"] for index in (6, 7, 8))
                if fields[11]["present"]:
                    values = {str(slot): entry[0]["value"] for slot, entry in enumerate(fields[11]["value"])
                              if entry[0]["present"]}
                    if phase == "initial":
                        assert values["609"] == values["615"] == 1
                        before.append({"609": values["609"], "615": values["615"]})
                    else:
                        assert [index for index, field in enumerate(fields) if field["present"]] == [11]
                        assert values == {"615": 3}
                        updates.append({"values": values, "body_hex": child.payload.hex(),
                                        "body_sha256": common.sha(child.payload)})
                if phase == "pickup" and fields[3]["present"]:
                    for slot, entry in enumerate(fields[3]["value"][1]["value"]):
                        if entry[0]["present"]:
                            values = [field["value"] for field in entry[0]["value"]]
                            if values[1] == key:
                                assert values[0] == 36366
                                membership.append({"slot": slot, "raw_kind": values[0], "key": stored["key"]})
                if phase == "pickup" and fields[5]["present"]:
                    assert fields[5]["value"][6][0]["value"] == key
                    equipment.append({"slot": 6, "key": stored["key"]})
    assert len(before) == len(updates) == len(item) == len(membership) == len(equipment) == 1
    result = {"id": "ordinary-Guardian-discovery010", "pickup": grant["pickup_incidents"],
              "initial": {"frame": initial["frame_order"], "history": before[0]},
              "publication": {name: published[name] for name in ("frame_order", "frame_ts", "conn_index")},
              "whole_publication_sha256": common.sha(bytes.fromhex(published["payload_hex"])),
              "sparse_history": updates[0], "native_item": item[0], "membership": membership[0],
              "equipment": equipment[0], "stored_power": 5, "stored_history": stored["native_history"],
              "decoder_patch_manifest": "progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json",
              "limits": ["Normal physical pickup, not a private discovery flag fixture",
                         "Shader609 is absent from the pickup delta and remains stored false",
                         "No whole-mission completion or general earned-reward claim"]}
    (OWN / "native-proof010.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"pickup": result["pickup"], "publication": result["publication"],
                      "history": updates[0]["values"], "complete_item_retail_match": True}))


if __name__ == "__main__":
    main()
