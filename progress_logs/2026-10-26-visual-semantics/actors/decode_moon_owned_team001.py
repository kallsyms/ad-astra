#!/usr/bin/env python3
"""Fresh full F12 team on the same wire connection as the restored Filter row."""
import argparse
import base64
import hashlib
import json
from pathlib import Path
import sys


def field(fields, offset):
    row, = [row for row in fields if row["offset"] == offset]
    assert row["present"]
    return row["value"]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("trace", "receipt", "elf", "tools", "output"):
        parser.add_argument("--" + name, type=Path, required=True)
    args = parser.parse_args()
    sys.path.insert(0, str(args.tools))
    from analyze_story_sensors import sensor_records
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits

    receipt = json.loads(args.receipt.read_text())
    assert receipt["status"] == "written"
    result = receipt["result"]
    character = int(result["player_character_key"], 16)
    control_body = base64.b64decode(result["rows"][0]["Body"])
    original = args.trace.read_bytes()
    rows, incomplete = [], 0
    for line in original.splitlines(keepends=True):
        if not line.endswith(b"\n"):
            incomplete = len(line)
            continue
        row = json.loads(line)
        if row.get("id") != 9:
            continue
        raw = bytes.fromhex(row["payload_hex"])
        if len(raw) < 17 or int.from_bytes(raw[9:13], "big") != 5:
            continue
        assert len(raw) == 17 + int.from_bytes(raw[13:17], "big")
        rows.append((row, raw[17:]))
    controls = [row for row, body in rows if body == control_body]
    assert controls and len({row["conn_index"] for row in controls}) == 1
    connection = controls[-1]["conn_index"]
    elf_sha = hashlib.sha256(args.elf.read_bytes()).hexdigest()
    assert elf_sha == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    matches = []
    for row, body in rows:
        if row["conn_index"] != connection:
            continue
        for record in sensor_records(body, True)["records"]:
            if record["key"] != "eaaf16e2" or record["variant"] != 12 or record["bits"] <= 2:
                continue
            bits = Bits(bytes.fromhex(record["payload_hex"]))
            reset, present = bool(bits.u(1)), bool(bits.u(1))
            if not present:
                continue
            authority = native.read(bits, 0x808022A5)
            sense = bool(bits.u(1))
            if sense:
                bits.u(1)
                bits.u(1)
                if bits.u(1):
                    native.read(bits, 0x80802C30)
                bits.u(32)
            assert bits.pos == record["bits"]
            child = field(authority, "3c")
            if field(child, "0") != character:
                continue
            team = field(child, "9") - 3
            assert 0 <= team < 32 and team == result["player_team"]
            matches.append(dict(frame=row["frame_order"], frame_ts=row.get("frame_ts"),
                conn_index=connection, key=record["key"], family=12, index=record["index"],
                reset=reset, sense_present=sense, consumed_bits=bits.pos,
                original_record=record, native_authority=authority, character_key=f"{character:016x}", team=team))
    assert matches and len({record["index"] for record in matches}) == 1
    output = dict(qualified=True, actual_team=matches[-1]["team"], character_key=f"{character:016x}",
        source_connection=connection, restored_control_frames=[row["frame_order"] for row in controls],
        F12=matches, trace_snapshot_bytes=len(original), ignored_incomplete_tail_bytes=incomplete,
        trace_snapshot_sha256=hashlib.sha256(original).hexdigest(), pristine_elf_sha256=elf_sha,
        scope="Fresh complete F12 on the actual restored-control connection, joined to captured actual character/team and native owned-player proof; original selection/admission trace retained for independent review.")
    with args.output.open("x") as stream:
        json.dump(output, stream, indent=2)
        stream.write("\n")
    print(json.dumps(dict(qualified=True, actual_team=output["actual_team"], character_key=output["character_key"], matches=len(matches))))


if __name__ == "__main__":
    main()
