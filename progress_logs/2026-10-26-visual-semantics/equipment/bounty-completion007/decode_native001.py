#!/usr/bin/env python3
"""Independently consume the private current-handler publications via native schemas."""
import argparse
import hashlib
import json
from pathlib import Path
import struct
import sys

REPO = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(REPO / "tools"))
from analyze_bap7b_capture import parse_bap7b_payload
from decode_bap_schema_bits import BitReader
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


class Bits(BitReader):
    def u(self, width):
        return self.read_uint(width)


def digest(blob):
    return hashlib.sha256(blob).hexdigest()


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("producer", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    source = args.producer.read_bytes()
    producer = json.loads(source)
    elf = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    assert digest(elf.read_bytes()) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    wanted = {int(producer[name], 16) for name in
              ["original_quest_key", "fixture_bounty_key", "successor_key"]}
    phases = []
    total = 0
    for phase in producer["phases"]:
        records, items, references, tombstones, selected, world = [], [], [], [], [], []
        for message in phase["messages"]:
            if message["id"] != 0x7b:
                continue
            payload = bytes.fromhex(message["payload_hex"])
            for parent in parse_bap7b_payload(message, payload):
                for child in parent.children:
                    row = dict(parent_type=parent.parent_type, parent_key=f"{parent.parent_key:016x}",
                               token=f"{child.token:08x}", key=f"{child.key:016x}",
                               bytes=len(child.payload), sha256=digest(child.payload))
                    if not child.payload:
                        row["tombstone"] = True
                        tombstones.append(row["key"])
                        records.append(row)
                        continue
                    schema = {0xeb4b8439: 0x80801714, 0x0eb6ac38: 0x80801732}.get(child.token)
                    if schema is None:
                        schema = native.client.schema_handle_for_token(child.token)[0]
                    bits = Bits(child.payload)
                    fields = native.read(bits, schema)
                    consumed = bits.nbit
                    padding = bits.remaining()
                    assert 0 <= padding < 8 and bits.read_uint(padding) == 0
                    row.update(schema=f"{schema:08x}", consumed_bits=consumed, padding_bits=padding,
                               present_root_fields=[i for i, field in enumerate(fields) if field["present"]])
                    records.append(row)
                    total += 1
                    if schema == 0x808017fd and fields[3]["present"]:
                        build = fields[3]["value"]
                        world.append(dict(schema_path="808017fd.root3",
                                          integer_level_field0=(build[0]["value"] - 0x80000000
                                                         if build[0]["present"] else None),
                                          fractional_level_field1=(struct.unpack(">f", struct.pack(">I", build[1]["value"]))[0]
                                                        if build[1]["present"] else None),
                                          effective_rank_field2_bits=build[2]["value"] if build[2]["present"] else None))
                    if schema == 0x80801732 and child.key in wanted:
                        item = dict(key=f"{child.key:016x}", raw_kind=fields[3]["value"] if fields[3]["present"] else None)
                        if fields[6]["present"]:
                            item["root6_counters"] = [entry[0]["value"] - 0x80000000 for entry in fields[6]["value"]]
                        items.append(item)
                    if schema != 0x80801714:
                        continue
                    if fields[3]["present"]:
                        entries = fields[3]["value"][1]["value"]
                        for slot, entry in enumerate(entries):
                            entry = entry[0]["value"]
                            key = entry[1]["value"]
                            if key in wanted:
                                references.append(dict(slot=slot, key=f"{key:016x}",
                                                       raw_kind=entry[0]["value"],
                                                       count=entry[2]["value"] - 0x80000000,
                                                       order=entry[3]["value"] - 0x80000000,
                                                       flags=entry[4]["value"] - 0x80000000))
                    if fields[8]["present"]:
                        layout = fields[8]["value"]
                        entries = layout[1]["value"]
                        selected.append(dict(field=8, count=layout[0]["value"],
                                             slots={str(i): entries[i][0]["value"] for i in [3, 5, 17]}))
                    if fields[12]["present"]:
                        values = [entry[0]["value"] - 0x80000000 for entry in fields[12]["value"]]
                        assert len(values) == 1024 and values == phase["stored"]["native_values"]
                        selected.append(dict(field=12, entry_count=len(values), value25=values[25],
                                             all_1024_equal_committed_snapshot=True))
        phases.append(dict(phase=phase["phase"], records=records, items=items,
                           matching_selected_references=references, tombstones=tombstones,
                           selected_fields=selected, world_build_updates=world,
                           generated_messages=[message for message in phase["messages"] if message["id"] != 0x7b]))
    incomplete, refused, complete, claimed, finished = phases
    bounty_key = producer["fixture_bounty_key"]
    original_key = producer["original_quest_key"]
    successor = producer["successor_key"]
    assert not refused["records"] and len(refused["generated_messages"]) == 1
    assert next(item for item in incomplete["items"] if item["key"] == bounty_key)["root6_counters"][0] == 29
    assert next(item for item in complete["items"] if item["key"] == bounty_key)["root6_counters"][0] == 30
    assert {bounty_key, original_key}.issubset(set(claimed["tombstones"]))
    assert next(item for item in claimed["items"] if item["key"] == successor)["raw_kind"] == 0x972d
    assert any(entry["key"] == successor for entry in claimed["matching_selected_references"])
    assert successor in finished["tombstones"]
    assert not finished["matching_selected_references"]
    if "initialized_level40_xp" in producer:
        assert len(claimed["world_build_updates"]) == 1
        assert claimed["world_build_updates"][0]["integer_level_field0"] is None
        assert claimed["world_build_updates"][0]["fractional_level_field1"] == 40.0
        for phase in producer["phases"]:
            assert phase["stored"]["character"]["level"] == 40
    result = dict(producer_sha256=digest(source), decoder_elf_sha256=digest(elf.read_bytes()),
                  decoder_address_delta=0x10000,
                  canonical_manifest="progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json",
                  nonempty_bodies_completely_consumed=total,
                  all_remaining_bits_zero_and_less_than_one_byte=True, phases=phases,
                  limits=["Offline actual generated-handler outputs; no new native UI observed.",
                          "Raw native integer codes are retained except explicitly biased root6/ref/native-scalar fields.",
                          "Target and EventKind are fixed server-policy associations; no denominator/scalar causal claim."])
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"nonempty_bodies": total, "phase_record_counts": [len(phase["records"]) for phase in phases],
                      "output_sha256": digest(args.output.read_bytes())}))


if __name__ == "__main__":
    main()
