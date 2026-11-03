#!/usr/bin/env python3
"""Decode complete original Crota authority and feedback with ELF descriptors."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

REPO = Path(__file__).resolve().parents[3]
sys.path.insert(0, str(REPO / "tools"))
from analyze_story_sensors import frames, sensor_records
from offline_actor_record import actor_authority
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits

TARGET = ("cbf226c5", 2, 10)


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def finish(bits):
    remaining = len(bits.data) * 8 - bits.pos
    assert 0 <= remaining < 8
    assert not remaining or bits.u(remaining) == 0


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--trace", type=Path, required=True)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--expected-trace-sha256", required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    assert not args.output.exists()
    assert digest(args.trace) == args.expected_trace_sha256
    assert digest(args.elf) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    catalog_path = REPO / "v2/internal/bap/content/crotas-end_sensor_catalog.json"
    catalog = json.loads(catalog_path.read_text())
    schemas = {}
    for scene in catalog["scenario"]["scenes"]:
        for sensor in scene["sensors"]:
            if sensor["sense_schema"]:
                schema = int(sensor["sense_schema"], 16)
                assert schemas.setdefault(sensor["variant"], schema) == schema
    authorities, feedback = [], []
    for connection, frame in frames(args.trace):
        if connection != 1 or frame["id"] not in (8, 9):
            continue
        packet = bytes.fromhex(frame["payload_hex"])
        if len(packet) < 17:
            continue
        kind = int.from_bytes(packet[9:13], "big")
        if frame["id"] == 9 and kind == 5:
            stream = sensor_records(packet[17:], True)
            for record in stream["records"]:
                if (record["key"], record["variant"], record["index"]) != TARGET:
                    continue
                bits = Bits(bytes.fromhex(record["payload_hex"]))
                reset, present = bool(bits.u(1)), bool(bits.u(1))
                # The existing lossless actor inspector handles native type38
                # command selectors, which NativeSchemaReader refuses.
                authority = actor_authority(bits) if present else None
                sensed_present = bool(bits.u(1))
                sensed = None
                if sensed_present:
                    sensed = dict(unknown_flag=bool(bits.u(1)), reset=bool(bits.u(1)),
                                  state_present=bool(bits.u(1)))
                    if sensed["state_present"]:
                        sensed["fields"] = native.read(bits, 0x808005D9)
                    sensed["sequence"] = bits.u(32)
                assert bits.pos == record["bits"]
                authorities.append(dict(original_frame=frame, epoch=stream["epoch"],
                                        sequence=stream["sequence"], record=record,
                                        reset=reset, authority_present=present,
                                        authority=authority, sensed_present=sensed_present,
                                        sensed=sensed, consumed_bits=bits.pos))
        elif frame["id"] == 8 and kind == 6:
            assert packet[17:21] == bytes(4)
            bits = Bits(packet[21:])
            prefix, records = bits.u(10), []
            while bits.u(1):
                key, family, index = f"{bits.u(32):08x}", bits.u(7) - 1, bits.u(16) - 32768
                present = bool(bits.u(1))
                start = bits.pos
                fields = native.read(bits, schemas[family]) if present else None
                end = bits.pos
                records.append(dict(key=key, family=family, index=index,
                                    schema=f"{schemas[family]:08x}", state_present=present,
                                    start_bit=start, end_bit=end, fields=fields,
                                    sequence=bits.u(32)))
            finish(bits)
            feedback.append(dict(original_frame=frame, prefix=prefix, records=records,
                                 all_bits_consumed=True))
    result = dict(id="actors.crota_shield_original001", trace_sha256=digest(args.trace),
                  elf_sha256=digest(args.elf), catalog_sha256=digest(catalog_path),
                  decoder_sha256=digest(Path(__file__)), target=TARGET,
                  authority_decoder="tools/offline_actor_record.py native-validated actor/type38 layout",
                  authority_decoder_sha256=digest(REPO / "tools/offline_actor_record.py"),
                  native_s05=authorities, complete_native_c06=feedback,
                  limit="Original complete records and native descriptors; visible/native-lifetime joins are separate.")
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    selected = [(row["original_frame"]["frame_order"], row["original_frame"]["frame_ts"],
                 record["fields"][9]["value"])
                for row in feedback for record in row["records"]
                if (record["key"], record["family"], record["index"]) == TARGET
                and record["fields"] and record["fields"][9]["present"]]
    print(json.dumps(dict(authorities=len(authorities), all_c06=len(feedback),
                          target_shield_feedback=selected)))


if __name__ == "__main__":
    main()
