#!/usr/bin/env python3
"""Decode complete original Hash input trial packets with pristine ELF schemas."""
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
    args = parser.parse_args()
    sys.path.insert(0, str(args.tools))
    from analyze_story_sensors import sensor_records
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits

    sha = lambda path: hashlib.sha256(path.read_bytes()).hexdigest()
    assert sha(args.elf) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    trial = "hash-filter001"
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
                entries = [field(item, "30") for item in field(vector, "10")]
                assert field(vector, "0") == len(entries) == 1
                predicate, = entries
                assert predicate["handle"] == "80800952"
                assert field(predicate["fields"], "0") == 1
                row["hash"] = field(predicate["fields"], "4")
                assert row["hash"] in (0, 0x1C450A3D)
            decoded.append(row)

    joins = []
    selected = []
    for label, expected in [("A-authored-control", 0x1C450A3D), ("B-zero-hash", 0),
                            ("C-authored-restored", 0x1C450A3D), ("cleanup-authored-original", 0x1C450A3D)]:
        path = out / "case001" / (label + "-receipt.json")
        receipt = json.loads(path.read_text())
        row, = [item for item in decoded if item["record"]["variant"] == 33
                and item["sequence"] == receipt["result"]["sensor_sequence_after"]
                and abs(item["original_frame"]["frame_ts"] * 1000 - receipt["finished_unix_milli"]) < 1000]
        assert receipt["status"] == "written" and row["hash"] == expected
        assert row["record"]["payload_hex"] == receipt["result"]["retained_record_hex"]
        assert row["record"]["bits"] == receipt["result"]["retained_record_bits"] == 73
        assert row["reset"] and row["sensed_present"] is None
        joins.append(dict(label=label, case_id=receipt["case_id"], receipt_sha256=sha(path),
                          frame=row["original_frame"]["frame_order"], sequence=row["sequence"],
                          hash=row["hash"], bits=73))
        selected.append(row)
    a, b, c, cleanup = [bytes.fromhex(row["record"]["payload_hex"]) for row in selected]
    changed = [bit for bit in range(73) if ((a[bit // 8] ^ b[bit // 8]) >> (7 - bit % 8)) & 1]
    assert a == c == cleanup and changed and all(41 <= bit < 73 for bit in changed)
    first, last = joins[0]["frame"], joins[-1]["frame"]
    intervening = [row for row in decoded if first <= row["original_frame"]["frame_order"] <= last]
    assert all(row["record"]["variant"] == 33 for row in intervening)
    assert all(item["variant"] in (15, 33) for row in selected for item in row["all_stream_records"])
    result = dict(trace=str(trace), trace_sha256=sha(trace), pristine_ELF_sha256=sha(args.elf),
                  decoder_sha256=sha(Path(__file__)), schemas=roots_to_json(roots), records=decoded,
                  measured_joins=joins, changed_measured_bits=changed,
                  measured_F4_F12_publications=0,
                  checks="All original F33/F4/F12 target records consume exactly. Four measured F33 originals retain singleton Hash Include 0; only Hash bits change and all original bytes restore. Reset true is held, with no F33 sensed schema or tail bit.",
                  limit="Original wire proof; same-owner native brackets and actual images are separate evidence.")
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
