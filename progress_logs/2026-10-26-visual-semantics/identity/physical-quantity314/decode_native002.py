#!/usr/bin/env python3
"""Consume the complete offline314 output using the installed native schemas."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

REPO = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(REPO / "tools"))
from analyze_bap7b_capture import parse_bap7b_payload
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def digest(data):
    return hashlib.sha256(data).hexdigest()


def field(fields, offset):
    row = next(row for row in fields if row["offset"] == offset)
    if not row["present"]:
        raise ValueError(f"required field+{offset} absent")
    return row["value"]


def finish(bits):
    consumed = bits.pos
    padding = len(bits.data) * 8 - consumed
    assert 0 <= padding < 8 and bits.u(padding) == 0
    return dict(consumed_bits=consumed, zero_padding_bits=padding)


def nonce(fields):
    source = field(fields, "0")
    return dict(source_serial=field(source, "0") - 0x80000000,
                source_character=f'{field(source, "8"):016x}',
                allocation_id=field(fields, "10") - 0x80000000)


def allocation(fields):
    slots = field(fields, "8")
    assert len(slots) == 64
    result = []
    for index, wrapper in enumerate(slots):
        value = field(wrapper, "38")
        if not any(row["present"] for row in value):
            continue
        result.append(dict(slot=index, kind_wire=field(value, "0"),
                           quantity=field(value, "4") - 0x80000000,
                           category=field(value, "8") - 1,
                           nonce=nonce(field(value, "10"))))
    return dict(counter=field(fields, "0") - 0x80000000,
                slot_capacity=len(slots), changed_slots=result)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("producer", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    raw = args.producer.read_bytes()
    producer = json.loads(raw)
    assert producer["offline_only"] is True
    elf = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    elf_sha = digest(elf.read_bytes())
    assert elf_sha == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    request = bytes.fromhex(producer["pickup_payload_hex"])
    assert int.from_bytes(request[:2], "big") == 0x259
    request_bits = Bits(request[2:])
    request_fields = native.read(request_bits, 0x80801757)
    decoded_request = dict(category=field(request_fields, "0") - 1,
                           nonce=nonce(field(request_fields, "8")),
                           **finish(request_bits))
    assert decoded_request["category"] == 5
    assert decoded_request["nonce"]["allocation_id"] == 3
    assert decoded_request["nonce"]["source_character"] == "2000000011f35ec8"

    phases = []
    body_count = tombstone_count = 0
    for phase in producer["phases"]:
        records, allocations, quest_updates, completions = [], [], [], []
        for message in phase["messages"]:
            payload = bytes.fromhex(message["payload_hex"])
            assert digest(payload) == message["sha256"]
            if message["id"] == 0x0b:
                assert payload[:4] == bytes.fromhex("00c80259")
                bits = Bits(payload[4:])
                values = native.read(bits, 0x808017ab)
                common = field(values, "0")
                completion = dict(context=message["context"], result=field(common, "0") - 1,
                                  version=field(common, "4") - 0x80000000,
                                  nonce=nonce(field(values, "8")), **finish(bits))
                assert completion["nonce"] == dict(source_serial=0,
                                                     source_character="0000000000000000",
                                                     allocation_id=0)
                completions.append(completion)
                continue
            assert message["id"] == 0x7b
            for parent in parse_bap7b_payload(message, payload):
                for child in parent.children:
                    row = dict(parent_type=parent.parent_type,
                               parent_key=f"{parent.parent_key:016x}",
                               token=f"{child.token:08x}", key=f"{child.key:016x}",
                               bytes=len(child.payload), sha256=digest(child.payload))
                    if not child.payload:
                        row["tombstone"] = True
                        tombstone_count += 1
                        records.append(row)
                        continue
                    schema = {0xeb4b8439: 0x80801714, 0x0eb6ac38: 0x80801732}.get(child.token)
                    if schema is None:
                        schema = native.client.schema_handle_for_token(child.token)[0]
                    bits = Bits(child.payload)
                    values = native.read(bits, schema)
                    row.update(schema=f"{schema:08x}", **finish(bits),
                               present_offsets=[v["offset"] for v in values if v["present"]])
                    records.append(row)
                    body_count += 1
                    if schema == 0x80801714:
                        allocation_field = next(v for v in values if v["offset"] == "3bd0")
                        if allocation_field["present"]:
                            allocations.append(allocation(allocation_field["value"]))
                    if schema == 0x80801732 and child.key == int(producer["quest_key"], 16):
                        counters = [field(v, "4") - 0x80000000 for v in field(values, "88")]
                        quest_updates.append(dict(key=f"{child.key:016x}",
                                                  raw_kind=field(values, "24"), counters=counters))
        phases.append(dict(name=phase["name"], records=records,
                           allocations=allocations, quest_updates=quest_updates,
                           completions=completions))
    drop, denied, pickup = phases
    assert [p["name"] for p in phases] == ["drop", "mismatched_binding_refused", "pickup1"]
    assert len(drop["allocations"]) == 1
    assert drop["allocations"][0] == dict(counter=4, slot_capacity=64, changed_slots=[
        dict(slot=0, kind_wire=35893, quantity=1, category=5, nonce=decoded_request["nonce"])])
    assert not denied["records"] and denied["completions"][0]["result"] == 1
    assert len(pickup["allocations"]) == 1
    assert pickup["allocations"][0] == dict(counter=4, slot_capacity=64, changed_slots=[
        dict(slot=0, kind_wire=32767, quantity=0, category=0,
             nonce=dict(source_serial=0, source_character="0000000000000000", allocation_id=0))])
    assert pickup["quest_updates"] == [dict(key="6f53ca7150de903c", raw_kind=39118,
                                            counters=[5, 0, 0, 0, 0, 0, 0, 0])]
    assert pickup["completions"][0]["result"] == 0
    result = dict(id="physical-quantity314-native-proof002", offline_only=True,
                  producer_sha256=digest(raw), elf_sha256=elf_sha, schema_address_delta=0x10000,
                  canonical_manifest="progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json",
                  nonempty_bodies_completely_consumed=body_count, tombstones=tombstone_count,
                  all_body_and_completion_padding_zero=True, request=decoded_request, phases=phases,
                  limits=["Offline normal-handler fixture only; no live kill, pickup, native read or UI observed.",
                          "Wire Quantity1 is the allocation carrier; server credit1 is independently selected from the persisted policy/binding. Native creation does not load that wire Quantity.",
                          "Completion result1 is a generic refusal code in this offline negative, not an error-name/UI/retry/removal claim."])
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(nonempty_bodies=body_count, tombstones=tombstone_count,
                          phase_records=[len(p["records"]) for p in phases],
                          output_sha256=digest(args.output.read_bytes()))))


if __name__ == "__main__":
    main()
