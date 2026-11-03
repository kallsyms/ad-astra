#!/usr/bin/env python3
"""Decode actual stored-Power input publications with pinned native descriptors."""

import hashlib
import json
from pathlib import Path
import struct
import sys

REPO = Path(__file__).resolve().parents[4]
OWN = Path(__file__).resolve().parent
sys.path.insert(0, str(REPO / "tools"))
from decode_bap_schema_bits import BitReader
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


class Reader(BitReader):
    def u(self, width):
        return self.read_uint(width)


def parse_whole(data):
    count, = struct.unpack_from(">I", data)
    position, children = 4, []
    for _ in range(count):
        parent, key, sequence, flags, child_count = struct.unpack_from(">IQIBI", data, position)
        position += 21
        assert parent in (0, 4) and flags == 0
        for _ in range(child_count):
            token, child, length = struct.unpack_from(">IQI", data, position)
            position += 16
            body = data[position:position + length]
            assert len(body) == length
            position += length
            children.append({"parent_type": parent, "parent_key": f"{key:016x}",
                             "sequence": sequence, "token": f"{token:08x}",
                             "key": f"{child:016x}", "body_hex": body.hex()})
    assert position == len(data)
    return children


def main():
    elf = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    with elf.open("rb") as stream:
        elf_sha = hashlib.file_digest(stream, "sha256").hexdigest()
    assert elf_sha == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    records = json.loads((OWN / "producer-records001.json").read_text())
    summaries, complete = {}, 0
    for record in records:
        power = record["typed_grant_input"]["power_level"]
        assert record["stored_item"]["power_level"] == power
        assert record["saved_talents_override_fallback"]
        target = record["stored_item"]["runtime_key_hex"]
        payload = bytes.fromhex(record["whole_payload_hex"])
        children = parse_whole(payload)
        assert children == record["children"]
        summary = {"stored_power": power, "target_key": target,
                   "fresh_independent_DB": True,
                   "character_level": record["after_character"]["level"],
                   "aggregate_light_after_equip": record["after_character"]["light"],
                   "aggregate_light_before_equip": record["before_character"]["light"],
                   "whole_payload_bytes": len(payload),
                   "whole_payload_sha256": hashlib.sha256(payload).hexdigest(), "bodies": []}
        for child in children:
            handle = {"30d274d2": 0x808017FD, "b5df2907": 0x808018C7,
                      "eb4b8439": 0x80801714, "0eb6ac38": 0x80801732}[child["token"]]
            body = bytes.fromhex(child["body_hex"])
            reader = Reader(body)
            fields = native.read(reader, handle)
            consumed = reader.nbit
            padding = len(body) * 8 - consumed
            assert 0 <= padding <= 7 and reader.u(padding) == 0
            complete += 1
            summary["bodies"].append({"token": child["token"], "key": child["key"],
                                      "bytes": len(body), "consumed_bits": consumed,
                                      "zero_padding_bits": padding,
                                      "sha256": hashlib.sha256(body).hexdigest()})
            if child["token"] == "30d274d2":
                vector = fields[3]["value"][13]["value"]
                pairs = [[row[0]["value"][0]["value"] - 128,
                          row[0]["value"][1]["value"] - 0x80000000] for row in vector]
                assert len(pairs) == 16 and sum(index == 11 for index, _ in pairs) == 1
                attack = next(value for index, value in pairs if index == 11)
                assert attack == power
                summary.update(primary_pairs=pairs, native_attack_value=attack,
                               world_body_sha256=hashlib.sha256(body).hexdigest())
            if child["token"] == "0eb6ac38" and child["key"] == target:
                assert fields[3]["value"] == 0x8E17
                levels = [fields[2]["value"][0]["value"] - 0x80000000,
                          fields[2]["value"][1]["value"] - 0x80000000,
                          fields[2]["value"][2]["value"] - 0x8000]
                assert levels == [1, 1, 0]
                summary.update(native_creation_tuple=levels,
                               target_full_body_sha256=hashlib.sha256(body).hexdigest())
        assert "native_attack_value" in summary and "native_creation_tuple" in summary
        summaries[record["case"]] = summary
    assert len(summaries) == 2
    low, high = summaries["power5"], summaries["power100"]
    assert low["target_full_body_sha256"] == high["target_full_body_sha256"]
    other_low = [row for row in low["primary_pairs"] if row[0] != 11]
    other_high = [row for row in high["primary_pairs"] if row[0] != 11]
    assert other_low == other_high
    reviews = [json.loads(line) for line in (REPO / "progress_logs/2026-10-26-visual-semantics/inventory/root-result-reviews.jsonl").read_text().splitlines()]
    endpoint = next(row for row in reviews if row["review_id"] == "root-equipment-world-attack-cohort001")
    assert endpoint["status"] == "verified-causal"
    result = {"status": "actual_stored_power_to_unique_native_attack11_input_association_passed",
              "canonical_elf_sha256": elf_sha,
              "canonical_manifest": "progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json",
              "producer_records_sha256": hashlib.sha256((OWN / "producer-records001.json").read_bytes()).hexdigest(),
              "complete_native_bodies": complete, "summaries": summaries,
              "all_other15_primary_entries_held": True,
              "saved_talents_and_complete_target_item_body_held": True,
              "accepted_native_endpoint": {"review": endpoint["review_id"], "root_review": 181,
                                           "scope": endpoint["acceptance_scope"],
                                           "same_primary_Index11_Value5_and100": True},
              "limits": ["No new UI/gameplay or damage intervention; fresh independent offline stores, not same-item ABA.",
                         "Ordinary Equip changes aggregate Light2→18 between these cases; no sole-whole-World-field or isolated damage-effect claim.",
                         "Native full target155B body remains identical with creation1/required1/quality0; stored Power5/100 is a distinct raw indexed Attack input here.",
                         "No tooltip, universal storedPower/nativelevel formula, arbitrary grant policy, armor/otherbucket or range/domain qualification."]}
    output = OWN / "native-decode001.json"
    output.write_text(json.dumps(result, indent=2) + "\n")
    print(output, hashlib.sha256(output.read_bytes()).hexdigest(), "complete_bodies", complete)


if __name__ == "__main__":
    main()
