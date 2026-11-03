#!/usr/bin/env python3
"""Check actual encrypted-writer test outputs against pristine native schemas."""

import argparse
import hashlib
import json
from pathlib import Path
import re
import sys


def field(fields, offset):
    row, = [row for row in fields if row["offset"] == offset]
    if not row["present"]:
        raise ValueError(f"native field+{offset} absent")
    return row["value"]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--log", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    sys.path.insert(0, str(args.tools))
    from analyze_bap7b_capture import parse_bap7b_payload
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits

    elf_sha = hashlib.sha256(args.elf.read_bytes()).hexdigest()
    if elf_sha != "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8":
        raise ValueError("unqualified pristine native ELF")
    log = args.log.read_text()
    if "\nPASS\n" not in log or "--- FAIL:" in log:
        raise ValueError("focused checks did not pass")
    matches = re.findall(
        r"REMOTE_COMPACT_LIGHT_OUTPUT stage=([^ ]+) value=(\d+) payload_hex=([0-9a-f]+) full_body_hex=([0-9a-f]+)", log)
    if [(stage, int(value)) for stage, value, _, _ in matches] != [
            ("A", 8), ("B", 42), ("A2", 8), ("original-cleanup", 8)]:
        raise ValueError("actual writer outputs are incomplete or out of order")
    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    decoded = []
    for stage, value, payload_hex, body_hex in matches:
        parent, = parse_bap7b_payload({}, bytes.fromhex(payload_hex))
        if parent.parent_type != 2 or parent.parent_key != 0x4000000007BAD13F or len(parent.children) != 3:
            raise ValueError("wrong outgoing compact parent or companion count")
        children = []
        for child in parent.children:
            schema = {0x3E3ACE74: 0x808018B7, 0xE274E8AF: 0x80801810}.get(child.token)
            if schema is None:
                raise ValueError("unexpected public child")
            bits = Bits(child.payload)
            fields = native.read(bits, schema)
            native_bits = bits.pos
            padding_bits = len(child.payload) * 8 - native_bits
            if not 0 <= padding_bits < 8:
                raise ValueError("native schema extent differs from child length")
            if any(bits.u(1) for _ in range(padding_bits)):
                raise ValueError("nonzero native transport padding")
            children.append(dict(token=f"{child.token:08x}", key=f"{child.key:016x}",
                                 body_hex=child.payload.hex(), fields=fields,
                                 native_consumed_bits=native_bits, padding_bits=padding_bits))
        full, = [child for child in children if child["body_hex"] == body_hex]
        # Derive the value span from the pristine descriptors, not a cached bit offset.
        prefix = Bits(bytes.fromhex(body_hex))
        root_fields, _ = native.layout(0x80801810)
        for declaration in root_fields[:3]:
            if not prefix.u(1):
                raise ValueError("test full compact prefix is not present")
            prefix.u(declaration.bit_width)
        if not prefix.u(1):
            raise ValueError("display absent")
        display_fields, _ = native.layout(0x808016F8)
        if not prefix.u(1):
            raise ValueError("level absent")
        prefix.u(display_fields[0].bit_width)
        if not prefix.u(1):
            raise ValueError("Light absent")
        full["light_value_start_bit"] = prefix.pos
        full["light_value_width"] = display_fields[1].bit_width
        if (prefix.u(display_fields[1].bit_width) ^ 0x80000000) != int(value):
            raise ValueError("descriptor-derived scalar span differs")
        display = field(full["fields"], "c")
        light = field(display, "4") ^ 0x80000000
        if light != int(value) or field(full["fields"], "0") != 0x200000000EF35EC8:
            raise ValueError("native Light/key differs from requested recipient value")
        decoded.append(dict(stage=stage, light=light, sequence=parent.sequence,
                            flags=parent.flags, children=children))
    baseline, treatment, restored, cleanup = decoded
    if [row["sequence"] for row in decoded] != list(range(4)):
        raise ValueError("ordinary per-recipient sequence did not advance")
    for row in decoded[1:]:
        if row["flags"] != baseline["flags"]:
            raise ValueError("ordinary parent flags changed")
        for old, new in zip(baseline["children"], row["children"], strict=True):
            if (old["token"], old["key"]) != (new["token"], new["key"]):
                raise ValueError("child identity/order changed")
            if old["body_hex"] == new["body_hex"]:
                continue
            if row is not treatment or old["token"] != "e274e8af":
                raise ValueError("unexpected body delta or incomplete restoration")
            desired = json.loads(json.dumps(new["fields"]))
            field(desired, "c")[1]["value"] = field(field(old["fields"], "c"), "4")
            if desired != old["fields"]:
                raise ValueError("another native compact leaf changed")
    a, b, a2, original = [bytes.fromhex(next(child["body_hex"] for child in row["children"]
                                               if child["token"] == "e274e8af" and child["fields"][3]["present"]))
                          for row in decoded]
    if a != a2 or a != original or len(a) != len(b):
        raise ValueError("full compact body not restored")
    changes = [bit for bit in range(len(a) * 8) if ((a[bit // 8] ^ b[bit // 8]) >> (7 - bit % 8)) & 1]
    if len(changes) != 2:
        raise ValueError("expected exact two-bit8/42 scalar difference")
    result = dict(status="passed", pristine_elf_sha256=elf_sha,
                  log_sha256=hashlib.sha256(args.log.read_bytes()).hexdigest(),
                  actual_writer_records=decoded, sole_native_leaf="80801810.field3/808016f8.field1",
                  changed_full_body_bits=changes, full_body_restoration=True,
                  link_and_join_companions_identical=True,
                  scope="Offline typed sender/writer qualification; no native UI effect claimed",
                  fixture_shape_limit="These test outputs contain a34-byte full compact and4-byte Join companion. Prior paired005 had39/9 bytes: its additional publicJoinState Unknown04/Unknown08 present values consume40 more bits, after Light. No child changes length across this8/42/8/cleanup block. Actual live full-cache/Join bodies must be decoded afresh.")
    with args.output.open("x") as file:
        json.dump(result, file, indent=2)
        file.write("\n")
    print(json.dumps({key: result[key] for key in ["status", "sole_native_leaf", "changed_full_body_bits", "full_body_restoration"]}))


if __name__ == "__main__":
    main()
