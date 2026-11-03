"""Lossless original S05/task6 decoding; offline Go logs are labeled separately."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import sys


def require(value, message):
    if not value:
        raise RuntimeError(message)


def field(rows, offset):
    row, = [row for row in rows if row["offset"] == offset]
    require(row["present"], "missing native field " + offset)
    return row["value"]


def decode_body(body, action, native, actor, bits_type, sensor_records):
    stream = sensor_records(body, True)
    expected = ([(1, 5)] if action == "setup" else []) + [(2, 6)]
    observed = [(r["variant"], r["index"]) for r in stream["records"]]
    require(observed in (expected, expected + [(15, 0)]),
            "foreign/omitted whole authority companion")
    for row in stream["records"]:
        require(row["key"] == ("4786c0e0" if row["variant"] == 15 else "420903e4"),
                "foreign companion registry")
    record, = [r for r in stream["records"] if r["variant"] == 2]
    require(record["key"] == "420903e4", "foreign pilot registry")
    ranges = []
    old = actor.command

    def command(bits):
        start = bits.pos
        value = old(bits)
        ranges.append((start, bits.pos, value))
        return value

    actor.command = command
    try:
        decoded = actor.decode_actor_record(record)
    finally:
        actor.command = old
    require(decoded["authority_present"] and not decoded["authority_reset"]
            and not decoded["sensed_present"], "not one complete ordinary F2 authority")
    payload = bytes.fromhex(record["payload_hex"])
    padding = bits_type(payload)
    padding.pos = record["bits"]
    count = len(payload) * 8 - padding.pos
    require(0 <= count < 8 and (count == 0 or padding.u(count) == 0), "nonzero final padding")
    authority = decoded["authority"]
    require(authority["unknown_04"] == authority["unknown_05"] == 0
            and authority["enabled"] == (action != "restore")
            and "transform" not in authority and "passengers" not in authority,
            "unexpected authority input")
    bodies = []
    for start, end, legacy in ranges:
        bits = bits_type(payload)
        bits.pos = start
        require(bits.u(4) - 1 == 9 and bits.u(2) - 1 == 0, "wrong actual native selectors")
        key = native.read(bits, 0x808008D3)
        value = native.read(bits, 0x808007B3)
        require(bits.pos == end and value == [], "native task/value extent differs")
        reference = field(key, "c")
        require([field(key, n) for n in ("0", "4", "8")] == [0x07EBF354, 0x5783B29A, 0x811C9DC5]
                and [field(reference, n) for n in ("0", "4", "6")] == [0x811C9DC5, 0, 32767]
                and field(key, "14") - 1 == -1 and field(key, "15") - 128 == 0,
                "native descriptor task6/reference/signed fields differ")
        require(legacy["key_schema"] == "808008d3" and legacy["value_schema"] == "808007b3",
                "independent whole actor parser disagrees")
        bodies.append(dict(start_bit=start, end_bit=end, native_key=key, native_value=value, legacy=legacy))
    require((len(bodies) == 1) == (action == "publish"), "task vector is not exactly once")
    if action == "publish":
        require(authority["commands"]["revision"] == 1
                and authority["commands"]["starting_cursor"] == 0
                and len(authority["commands"]["entries"]) == 1,
                "unexpected command revision/cursor/count")
    return dict(action=action, sequence=stream["sequence"], complete_original_S05_body_hex=body.hex(),
                all_framed_records=stream["records"], complete_actor=decoded,
                native_command_bodies=bodies, actor_extent_bits=record["bits"], padding_bits=count,
                scoreboard_companion_framing_only=observed != expected)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    mode = parser.add_mutually_exclusive_group(required=True)
    mode.add_argument("--trace", type=Path)
    mode.add_argument("--go-log", type=Path)
    parser.add_argument("--receipts", type=Path)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    sys.path.insert(0, str(args.tools))
    import offline_actor_record as actor
    from analyze_story_sensors import sensor_records
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits
    sha = lambda path: hashlib.sha256(path.read_bytes()).hexdigest()
    require(sha(args.elf) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8",
            "canonical ELF differs")
    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    result = []
    if args.go_log:
        for line in args.go_log.read_text().splitlines():
            row = json.loads(line)
            match = re.search(r"PERFORMANCE577_WHOLE_S05 action=(\w+) hex=([0-9a-f]+)", row.get("Output", ""))
            if match:
                result.append(decode_body(bytes.fromhex(match[2]), match[1], native, actor, Bits, sensor_records))
        scope = "CPU normal-writer log only; no actual client delivery/native execution/gameplay claim"
    else:
        require(args.receipts is not None, "actual terminal receipt journal required")
        written = [json.loads(line) for line in args.receipts.read_text().splitlines()
                   if json.loads(line).get("status") == "written"]
        wanted = {r["result"]["sensor_sequence_after"]: r for r in written}
        require(len(wanted) == len(written) == 3, "not exactly three finite whole writes")
        for line in args.trace.read_text().splitlines():
            row = json.loads(line)
            if row.get("direction") != "server_to_client" or row.get("id") != 9:
                continue
            payload = bytes.fromhex(row["payload_hex"])
            if len(payload) < 17 or int.from_bytes(payload[9:13], "big") != 5:
                continue
            require(len(payload) == 17 + int.from_bytes(payload[13:17], "big"), "incomplete original S05")
            sequence = sensor_records(payload[17:], True)["sequence"]
            receipt = wanted.get(sequence)
            if receipt is None or row["context"] != receipt["result"]["response_context_after"]:
                continue
            require(receipt["result"]["requested"] == receipt["result"]["committed"], "whole snapshot not committed")
            decoded = decode_body(payload[17:], receipt["request"]["action"], native, actor, Bits, sensor_records)
            decoded.update(frame=row["frame_order"], connection=row["conn_index"],
                           request_sha256=receipt["request_sha256"], original_payload_sha256=hashlib.sha256(payload).hexdigest())
            result.append(decoded)
        scope = "actual original full S05/receipt/native descriptors; received/task execution and visible effect remain separate"
    require([r["action"] for r in result] == ["setup", "publish", "restore"], "missing/duplicate/out-of-order finite write")
    report = dict(scope=scope, input_sha256=sha(args.go_log or args.trace), canonical_elf_sha256=sha(args.elf), writes=result)
    with args.output.open("x") as stream:
        json.dump(report, stream, indent=2)
        stream.write("\n")
    print(json.dumps(dict(complete_F2_records=len(result), task6_bodies=sum(len(r["native_command_bodies"]) for r in result))))


if __name__ == "__main__":
    main()
