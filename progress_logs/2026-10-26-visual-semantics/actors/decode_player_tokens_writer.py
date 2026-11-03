#!/usr/bin/env python3
"""Decode complete private-test F12 output using the pinned native ELF."""
import argparse
import copy
import hashlib
import json
from pathlib import Path
import sys


sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/source/tools")
from analyze_story_sensors import sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def field(fields, offset):
    matches = [item for item in fields if item["offset"] == offset]
    value, = matches
    assert value["present"]
    return value["value"]


def tokens(fields):
    player = field(fields, "3c")
    vector = field(player, "c")
    count = field(vector, "0")
    values = [field(entry, "4") for entry in field(vector, "4")]
    assert count == len(values) <= 8
    return values


def without_tokens(fields):
    result = copy.deepcopy(fields)
    vector = field(field(result, "3c"), "c")
    for entry in vector:
        if entry["offset"] == "0":
            entry["value"] = 0
        elif entry["offset"] == "4":
            entry["value"] = []
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--log", required=True, type=Path)
    parser.add_argument("--elf", required=True, type=Path)
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    elf_sha = hashlib.sha256(args.elf.read_bytes()).hexdigest()
    assert elf_sha == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    text = args.log.read_text()
    assert "\nPASS\n" in text and "--- FAIL:" not in text
    records = [json.loads(line.split("PLAYER_TOKENS_WRITER ", 1)[1])
               for line in text.splitlines() if "PLAYER_TOKENS_WRITER " in line]
    assert len(records) == 8
    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    decoded = []
    for record in records:
        stream = sensor_records(bytes.fromhex(record["body_hex"]), True)
        original, = stream["records"]
        assert (original["key"], original["variant"], original["index"]) == ("4786c0e0", 12, 5)
        assert original["payload_hex"] == record["record_hex"] and original["bits"] == record["record_bits"]
        bits = Bits(bytes.fromhex(original["payload_hex"]))
        reset, present = bool(bits.u(1)), bool(bits.u(1))
        assert reset and present
        fields = native.read(bits, 0x808022A5)
        sensed = bool(bits.u(1))
        assert not sensed and bits.pos == original["bits"]
        decoded.append(dict(stage=record["stage"], original_stream=stream, record=original,
                            reset=reset, authority_present=present, sensed_present=sensed,
                            consumed_bits=bits.pos, native_fields=fields, tokens=tokens(fields),
                            actual_writes=record["actual_writes"]))
    by_stage = {record["stage"]: record for record in decoded}
    for index in (0, 1):
        control, removed, restored = [by_stage[f"{phase}-{index}"] for phase in ("control", "remove", "restore")]
        assert control["native_fields"] == restored["native_fields"]
        assert without_tokens(control["native_fields"]) == without_tokens(removed["native_fields"])
        expected = [0x1C450A3D] if index == 0 else [11, 0x1C450A3D, 22]
        assert control["tokens"] == restored["tokens"] == expected
        assert removed["tokens"] == [value for value in expected if value != 0x1C450A3D]
    control = by_stage["same-token-merge-control"]
    removed = by_stage["remove-after-merge-control"]
    assert control["tokens"] == [11, 0x1C450A3D, 22] and removed["tokens"] == [11, 22]
    assert without_tokens(control["native_fields"]) == without_tokens(removed["native_fields"])
    result = dict(elf_sha256=elf_sha, test_log_sha256=hashlib.sha256(args.log.read_bytes()).hexdigest(),
                  decoder_sha256=hashlib.sha256(Path(__file__).read_bytes()).hexdigest(), records=decoded,
                  checks="All eight complete actual serialized F12 records consumed exactly; reset true and sensed absent on every leg. Both control/remove/restore groups change only token count/list, and restore the exact native authority. Post-merge removal is token-only.",
                  limit="Offline private-helper writer validation, not a live game field or visual result.")
    with args.output.open("x") as output:
        json.dump(result, output, indent=2)
        output.write("\n")
    print(json.dumps(dict(records=len(decoded), phases=[(row["stage"], row["tokens"], row["consumed_bits"]) for row in decoded])))


if __name__ == "__main__":
    main()
