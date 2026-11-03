#!/usr/bin/env python3
"""Decode original Lair reference trial packets using pristine ELF schemas."""
import argparse
import hashlib
import json
from pathlib import Path
import sys


def field(fields, offset):
    value, = [item for item in fields if item["offset"] == offset]
    assert value["present"]
    return value["value"]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--operation-trial", action="store_true")
    args = parser.parse_args()
    sys.path.insert(0, str(args.tools))
    from analyze_story_sensors import sensor_records
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits

    sha = lambda path: hashlib.sha256(path.read_bytes()).hexdigest()
    assert sha(args.elf) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    trial = "player-reference-operation001" if args.operation_trial else "player-reference001"
    out = args.root / "probe" / trial
    trace = args.root / "server" / ("traces-" + trial) / "decrypted_bap.jsonl"
    roots = {("4c63792c", 33, 67): (0x80800750, None),
             ("4c63792c", 4, 66): (0x808007D9, 0x80800387),
             ("4786c0e0", 12, 5): (0x808022A5, 0x80802C30)}
    reader = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    decoded = []
    for line in trace.read_text().splitlines():
        frame = json.loads(line)
        if frame.get("kind") != "bap_frame" or frame.get("direction") != "server_to_client" or frame["id"] != 9:
            continue
        packet = bytes.fromhex(frame["payload_hex"])
        if len(packet) < 17 or int.from_bytes(packet[9:13], "big") != 5:
            continue
        stream = sensor_records(packet[17:], True)
        for record in stream["records"]:
            key = record["key"], record["variant"], record["index"]
            if key not in roots:
                continue
            auth_root, sense_root = roots[key]
            bits = Bits(bytes.fromhex(record["payload_hex"]))
            reset, present = bool(bits.u(1)), bool(bits.u(1))
            authority = reader.read(bits, auth_root) if present else None
            sensed_present = bool(bits.u(1)) if sense_root is not None else None
            try:
                sensed = None
                if sensed_present and key[1] == 12:
                    unknown_flag, sense_reset, state_present = (bool(bits.u(1)) for _ in range(3))
                    state = reader.read(bits, sense_root) if state_present else None
                    sensed = dict(unknown_flag=unknown_flag, reset=sense_reset, state=state,
                                  sequence=bits.u(32))
                elif sensed_present:
                    sensed = reader.read(bits, sense_root)
            except ValueError as error:
                raise ValueError((frame["frame_order"], key, record, bits.pos, str(error))) from error
            assert bits.pos == record["bits"], (key, bits.pos, record["bits"])
            row = dict(original_frame=frame, sequence=stream["sequence"], epoch=stream["epoch"],
                       all_stream_records=[{k: item[k] for k in ("key", "variant", "index", "bits")}
                                           for item in stream["records"]],
                       record=record, authority_schema=f"{auth_root:08x}",
                       sensed_schema=f"{sense_root:08x}" if sense_root else None,
                       reset=reset, authority_present=present, sensed_present=sensed_present,
                       native_authority=authority, native_sense=sensed, consumed_bits=bits.pos)
            if key[1] == 33 and present:
                vector = field(authority, "0")
                count = field(vector, "0")
                entries = [field(item, "30") for item in field(vector, "10")]
                assert count == len(entries) and count in (1, 2)
                assert entries[0]["handle"] == "80800952"
                assert field(entries[0]["fields"], "0") == 1
                assert field(entries[0]["fields"], "4") == 0x1C450A3D
                row["player_reference"], row["operation"] = None, None
                if count == 2:
                    assert entries[1]["handle"] == "808005f2"
                    row["operation"] = field(entries[1]["fields"], "0") - 1
                    assert row["operation"] in (0, 1)
                    if not args.operation_trial:
                        assert row["operation"] == 1
                    reference = field(entries[1]["fields"], "4")
                    row["player_reference"] = [field(reference, "0"), field(reference, "4") - 1,
                                               field(reference, "6") - 32768]
            decoded.append(row)

    joins = []
    labels = (["setup-owned-include", "A-include-control", "B-exclude", "C-include-restored",
               "cleanup-authored-original"] if args.operation_trial else
              ["setup-null-exclude", "A-null-control", "B-owned-reference", "C-null-restored",
               "cleanup-authored-original"])
    for label in labels:
        path = out / "case001" / (label + "-receipt.json")
        receipt = json.loads(path.read_text())
        matches = [row for row in decoded if row["record"]["variant"] == 33
                   and row["sequence"] == receipt["result"]["sensor_sequence_after"]
                   and abs(row["original_frame"]["frame_ts"] * 1000 - receipt["finished_unix_milli"]) < 1000]
        row, = matches
        assert receipt["status"] == "written"
        assert row["record"]["payload_hex"] == receipt["result"]["retained_record_hex"]
        assert row["record"]["bits"] == receipt["result"]["retained_record_bits"]
        assert row["reset"] and row["sensed_present"] is None
        joins.append(dict(label=label, case_id=receipt["case_id"], receipt_sha256=sha(path),
                          frame=row["original_frame"]["frame_order"], sequence=row["sequence"],
                          player_reference=row["player_reference"], operation=row["operation"], bits=row["record"]["bits"]))
    selected = [next(row for row in decoded if row["original_frame"]["frame_order"] == item["frame"]
                     and row["record"]["variant"] == 33) for item in joins]
    expected = ([[0x4786C0E0, 12, 5]] * 4 + [None] if args.operation_trial else
                [[0x811C9DC5, -1, -1], [0x811C9DC5, -1, -1], [0x4786C0E0, 12, 5], [0x811C9DC5, -1, -1], None])
    assert [row["player_reference"] for row in selected] == expected
    if args.operation_trial:
        assert [row["operation"] for row in selected] == [0, 0, 1, 0, None]
    a, b, c = [bytes.fromhex(selected[index]["record"]["payload_hex"]) for index in (1, 2, 3)]
    changed = [bit for bit in range(163) if ((a[bit // 8] ^ b[bit // 8]) >> (7 - bit % 8)) & 1]
    assert a == c and changed
    assert changed == [106, 107] if args.operation_trial else all(108 <= bit < 163 for bit in changed)
    assert selected[0]["record"]["payload_hex"] == selected[1]["record"]["payload_hex"]
    result = dict(trace=str(trace), trace_sha256=sha(trace), pristine_ELF_sha256=sha(args.elf),
                  decoder_sha256=sha(Path(__file__)), schemas=roots_to_json(roots), records=decoded,
                  measured_joins=joins, changed_measured_bits=changed,
                  checks=("Original complete F33/F4/F12 records consumed exactly. Fixed Hash and owned reference; measured Operation-only delta; Include control and restore identical. F33 reset true; no sensed schema/bit." if args.operation_trial else "Original complete F33/F4/F12 records consumed exactly. Fixed Hash and Exclude; measured reference-only delta; null control and restore identical. F33 reset true; no sensed schema/bit."),
                  limit="Actual wire qualification; original UI and same-owner native brackets remain separate evidence.")
    path = out / "native-original-s05-decode.json"
    with path.open("x") as output:
        json.dump(result, output, indent=2)
        output.write("\n")
    print(json.dumps(dict(records=len(decoded), joins=joins, changed_bits=changed)))


def roots_to_json(roots):
    return [{"key": key, "authority": f"{auth:08x}", "sensed": f"{sense:08x}" if sense else None}
            for key, (auth, sense) in roots.items()]


if __name__ == "__main__":
    main()
