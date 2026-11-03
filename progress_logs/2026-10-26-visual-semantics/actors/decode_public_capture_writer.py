#!/usr/bin/env python3
"""Decode complete offline public-capture writer bodies with pristine schemas."""
import argparse
import copy
import hashlib
import json
from pathlib import Path
import re
import sys

sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/source/tools")
from analyze_story_sensors import sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def dynamic(value, handle):
    found = []
    if isinstance(value, dict):
        if value.get("handle") == handle:
            found.append(value["fields"])
        for child in value.values():
            found.extend(dynamic(child, handle))
    elif isinstance(value, list):
        for child in value:
            found.extend(dynamic(child, handle))
    return found


def field(fields, offset):
    value, = [item for item in fields if item["offset"] == offset]
    assert value["present"]
    return value["value"]


def capture(fields):
    values, = dynamic(fields, "808029fe")
    reference = field(values, "10")
    return dict(revision=field(values, "0") - 0x80000000,
                reset_revision=field(values, "4") - 0x80000000,
                hold_reset=bool(field(values, "8")),
                owner_reset=field(values, "c") - 0x80000000,
                filter=dict(key=f"{field(reference, '0'):08x}",
                            family=field(reference, "4") - 1,
                            index=field(reference, "6") - 32768))


def without_capture_field(fields, offset):
    result = copy.deepcopy(fields)
    values, = dynamic(result, "808029fe")
    value, = [item for item in values if item["offset"] == offset]
    value["value"] = 0
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--log", type=Path, required=True)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    elf_sha = hashlib.sha256(args.elf.read_bytes()).hexdigest()
    assert elf_sha == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    text = args.log.read_text()
    assert "\nPASS\n" in text and "--- FAIL:" not in text
    rows = re.findall(r"PUBLIC_CAPTURE_WIRE leg=(\w+) body_hex=([0-9a-f]+) "
                      r"record_bits=(\d+) record_hex=([0-9a-f]+)", text)
    assert [row[0] for row in rows] == ["N", "B", "C", "D", "E"]
    reader = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    decoded = []
    expected = [(4, False), (4, True), (5, True), (5, False), (6, False)]
    for (leg, body_hex, record_bits, record_hex), (revision, held) in zip(rows, expected):
        stream = sensor_records(bytes.fromhex(body_hex), True)
        record, = stream["records"]
        assert (record["key"], record["variant"], record["index"]) == ("25211add", 4, 41)
        assert record["payload_hex"] == record_hex and record["bits"] == int(record_bits)
        bits = Bits(bytes.fromhex(record_hex))
        reset, authority_present = bool(bits.u(1)), bool(bits.u(1))
        assert not reset and authority_present
        fields = reader.read(bits, 0x808007D9)
        sensed_present = bool(bits.u(1))
        assert not sensed_present and bits.pos == record["bits"] == 401
        argument = capture(fields)
        assert argument == dict(revision=1, reset_revision=revision, hold_reset=held,
                                owner_reset=0, filter=dict(key="25211add", family=33, index=222))
        decoded.append(dict(leg=leg, original_body_hex=body_hex, original_stream=stream,
                            reset=reset, authority_present=authority_present,
                            sensed_present=sensed_present, consumed_bits=bits.pos,
                            capture=argument, native_fields=fields))
    for previous, current, changed in zip(decoded, decoded[1:], ["8", "4", "8", "4"]):
        assert without_capture_field(previous["native_fields"], changed) == without_capture_field(current["native_fields"], changed)
    assert without_capture_field(decoded[0]["native_fields"], "4") == without_capture_field(decoded[-1]["native_fields"], "4")
    result = dict(elf_sha256=elf_sha, authority_schema="808007d9",
                  test_log_sha256=hashlib.sha256(args.log.read_bytes()).hexdigest(),
                  decoder_sha256=hashlib.sha256(Path(__file__).read_bytes()).hexdigest(), records=decoded,
                  checks="Five complete actual queued-writer S05 bodies, each exactly one F4 and no companion controller. All401 record bits consumed with pristine native descriptors; reset false, authority present, sense absent. N/B/C/D/E have exact expected capture arguments. Adjacent native authorities change only the selected Boolean or reset revision, and final authority restores the Boolean with monotonic revision6.",
                  limit="Offline publisher/codec check only. No native application, visible progress, occupancy or elapsed-time result.")
    with args.output.open("x") as out:
        json.dump(result, out, indent=2)
        out.write("\n")
    print(json.dumps(dict(records=len(decoded), phases=[(row["leg"], row["capture"]["reset_revision"], row["capture"]["hold_reset"], row["consumed_bits"]) for row in decoded])))


if __name__ == "__main__":
    main()
