#!/usr/bin/env python3
"""Decode the four actual Capture.Filter queued-writer bodies with pristine schemas."""
import argparse
import copy
import hashlib
import json
from pathlib import Path
import re
import sys


def field(fields, offset):
    row, = [row for row in fields if row["offset"] == offset]
    assert row["present"]
    return row["value"]


def dynamic(value, handle):
    result = []
    if isinstance(value, dict):
        if value.get("handle") == handle:
            result.append(value["fields"])
        for child in value.values():
            result.extend(dynamic(child, handle))
    elif isinstance(value, list):
        for child in value:
            result.extend(dynamic(child, handle))
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("log", "tools", "elf", "output"):
        parser.add_argument("--" + name, type=Path, required=True)
    args = parser.parse_args()
    sys.path.insert(0, str(args.tools))
    from analyze_story_sensors import sensor_records
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits

    sha = lambda path: hashlib.sha256(path.read_bytes()).hexdigest()
    assert sha(args.elf) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    text = args.log.read_text()
    assert "\nPASS\n" in text and "--- FAIL:" not in text
    rows = re.findall(r"CAPTURE_FILTER_WIRE leg=(setup-B|N-control|B-excluded|C-original) "
                      r"body_hex=([0-9a-f]+) record_bits=(\d+) record_hex=([0-9a-f]+)", text)
    assert [row[0] for row in rows] == ["setup-B", "N-control", "B-excluded", "C-original"]
    reader = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    decoded, normalized, payloads = [], [], []
    for leg, body_hex, record_bits, record_hex in rows:
        stream = sensor_records(bytes.fromhex(body_hex), True)
        record, = stream["records"]
        setup = leg == "setup-B"
        assert (record["key"], record["variant"], record["index"]) == ("25211add", 33 if setup else 4, 226 if setup else 41)
        assert record["payload_hex"] == record_hex and record["bits"] == int(record_bits)
        raw = bytes.fromhex(record_hex)
        bits = Bits(raw)
        reset, authority_present = bool(bits.u(1)), bool(bits.u(1))
        assert reset == setup and authority_present
        authority = reader.read(bits, 0x80800750 if setup else 0x808007D9)
        detail = {}
        if setup:
            body = field(authority, "0")
            assert field(body, "0") == 2
            values = field(body, "10")
            assert len(values) == 2
            predicates = [field(value, "30") for value in values]
            assert all(predicate["selector_present"] and predicate["handle"] == "808008f2" for predicate in predicates)
            assert [field(predicate["fields"], "0") - 1 for predicate in predicates] == [0, 1]
            detail["predicates"] = ["PlayerInclude0", "PlayerExclude1"]
        else:
            capture, = dynamic(authority, "808029fe")
            reference = field(capture, "10")
            index = 226 if leg == "B-excluded" else 222
            assert (field(reference, "0"), field(reference, "4") - 1, field(reference, "6") - 32768) == (0x25211ADD, 33, index)
            assert [field(capture, offset) - 0x80000000 for offset in ("0", "4", "c")] == [1, 3, 0]
            assert not field(capture, "8")
            assert bits.u(1) == 0  # F4 has a sensed-presence flag; F33 does not.
            assert bits.pos == 401
            held = copy.deepcopy(authority)
            selected, = dynamic(held, "808029fe")
            row, = [row for row in selected if row["offset"] == "10"]
            row["value"] = None
            normalized.append(held)
            payloads.append(raw)
            detail["filter_index"] = index
        assert bits.pos == record["bits"]
        assert not any(raw[bit // 8] & (1 << (7 - bit % 8)) for bit in range(bits.pos, len(raw) * 8))
        decoded.append(dict(leg=leg, original_stream=stream, native_authority=authority,
                            consumed_bits=bits.pos, reset=reset, sense_present=False, **detail))
    assert all(authority == normalized[0] for authority in normalized)
    assert payloads[0] == payloads[2]
    changed = [bit for bit in range(401) if (payloads[0][bit // 8] ^ payloads[1][bit // 8]) & (1 << (7 - bit % 8))]
    assert len(changed) == 4
    result = dict(status="passed", records=decoded, changed_bits=changed,
                  full_primary_restore=True, extra_target_or_controller_records=0,
                  log_sha256=sha(args.log), pristine_elf_sha256=sha(args.elf),
                  decoder_sha256=sha(Path(__file__)),
                  scope="Offline actual queued writer only: fixed B setup; three complete F4 records differ only by Capture.Filter index222/226/222 at held reset3/false. No native application or visual acceptance.")
    with args.output.open("x") as output:
        json.dump(result, output, indent=2)
        output.write("\n")
    print(json.dumps(dict(records=len(decoded), bits=[record["consumed_bits"] for record in decoded],
                          changed_bits=changed, restored=True)))


if __name__ == "__main__":
    main()
