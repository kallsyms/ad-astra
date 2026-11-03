"""Resolve exact type6 link/details keys using registered offsets, not old counts."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import struct
import time

import read_received_compact022 as cache

SOURCE_SHA256 = "25ccb8a90c81954ffd055f1b141cd190a2fc83d596327fea24cd5cbbfaa0cbab"
cache.MAX_READ_BYTES = 32768


def source_guards(reader, source):
    for label in ("resource getter", "kind/class lookup", "kind6 descriptor branches",
                  "consumer double lookup and row bounds", "consumer row copy"):
        span = next(row for row in source["spans"] if row["label"] == label)
        start, raw = int(span["start"], 16), bytes.fromhex(span["raw_hex"])
        words = reader.many([("read32", p) for p in range(start, start + len(raw), 4)])
        if b"".join(struct.pack(">I", word) for word in words) != raw:
            raise RuntimeError("native details lookup/consumer code differs")


def row(reader, manager, slot, stride, schema, key):
    descriptor = manager + 0x49398 + 6 * 0x60 + slot * 0x10
    locations = [("read32", descriptor + index) for index in range(0, 16, 4)]
    header = reader.many(locations)
    offset, count_word, actual_stride, actual_schema = header
    count = struct.unpack(">h", struct.pack(">H", count_word & 0xFFFF))[0]
    if offset == 0xFFFFFFFF or not 1 <= count <= 64 or (actual_stride, actual_schema) != (stride, schema):
        raise RuntimeError("details descriptor offset/count/stride/schema differs")
    rows = (manager + 0x40A0 + offset) & 0xFFFFFFFF
    cache.address(rows, count * stride, 8)
    key_locations = [("read64", rows + index * stride) for index in range(count)]
    keys = reader.many(key_locations)
    matches = [index for index, value in enumerate(keys) if value == key]
    if len(matches) != 1:
        raise RuntimeError("exact details row key is not unique")
    address = rows + matches[0] * stride
    words = reader.many([("read32", address + index) for index in range(0, stride, 4)])
    raw = b"".join(struct.pack(">I", word) for word in words)
    if int.from_bytes(raw[:8], "big") != key:
        raise RuntimeError("details key changed during read")
    return dict(descriptor=descriptor, descriptor_words=header, address=address,
                raw_hex=raw.hex(), key_locations=key_locations, keys=keys)


def snapshot(reader, account, target):
    manager = reader.word(0x01AD5FA4)
    cache.address(manager, 0x49478, 4)
    link = row(reader, manager, 0, 16, 0x808018DC, account)
    details = row(reader, manager, 1, 1000, 0x8080188A, target)
    if int.from_bytes(bytes.fromhex(link["raw_hex"])[8:16], "big") != target:
        raise RuntimeError("account link does not select the exact character")
    raw = bytes.fromhex(details["raw_hex"])
    members = []
    for index in range(20):
        member = raw[8 + index * 48:8 + (index + 1) * 48]
        key = int.from_bytes(member[:8], "big")
        if key:
            members.append(dict(index=index, account_key=f"{key:016x}",
                                name=member[10:44].decode("utf-16-be").split("\0", 1)[0]))
    if len([member for member in members if member["account_key"] == f"{account:016x}"]) != 1:
        raise RuntimeError("requested account's member name is not unique")
    for value in (link, details):
        descriptor = value["descriptor"]
        if (reader.many(value["key_locations"]) != value["keys"] or
                reader.many([("read32", descriptor + index) for index in range(0, 16, 4)]) != value["descriptor_words"]):
            raise RuntimeError("details descriptor/key array changed during read")
    for value in (link, details):
        current = b"".join(struct.pack(">I", word) for word in reader.many([
            ("read32", value["address"] + offset)
            for offset in range(0, len(bytes.fromhex(value["raw_hex"])), 4)]))
        if current.hex() != value["raw_hex"]:
            raise RuntimeError("details link target/member payload changed after dynamic reads")
    if reader.word(0x01AD5FA4) != manager:
        raise RuntimeError("details manager changed during read")
    return dict(manager=manager, account_key=f"{account:016x}", target_key=f"{target:016x}",
                link=link, details=details, members=members)


def observe(client, source, ownership, account, target):
    ownership()
    reader = cache.Reader(client, seconds=4)
    source_guards(reader, source)
    first = snapshot(reader, account, target)
    second = snapshot(reader, account, target)
    source_guards(reader, source)
    ownership()
    if first != second:
        raise RuntimeError("details changed across complete observations")
    return dict(status="observed", native=second, guest_read_bytes=reader.bytes,
                limits="Non-atomic received type6 snapshot; strings require a separate DB/session/widget join")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--account-key", type=lambda value: int(value, 16), required=True)
    parser.add_argument("--target-key", type=lambda value: int(value, 16), required=True)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--source-sha256", required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    assert args.pid > 0 and args.start_ticks > 0 and 0 < args.account_key < 1 << 64 and 0 < args.target_key < 1 << 64
    raw = args.source.read_bytes()
    assert args.source_sha256 == SOURCE_SHA256
    assert hashlib.sha256(raw).hexdigest() == SOURCE_SHA256
    source = json.loads(raw)
    assert source["id"] == "P27-kind6-provider031"
    with args.output.open("x") as output:
        started = time.time()
        try:
            from rpcs3_assist_probe import process_identity
            from rpcs3_transition_state import verify_peer
            from rpcs3ctl import PineClient

            if process_identity() != (args.pid, args.start_ticks):
                raise RuntimeError("owned process generation differs")
            with Path(f"/proc/{args.pid}/exe").open("rb") as executable:
                digest = hashlib.sha256()
                for chunk in iter(lambda: executable.read(1024 * 1024), b""):
                    digest.update(chunk)
                if digest.hexdigest() != cache.RUNTIME_SHA256:
                    raise RuntimeError("custom RPCS3 executable differs")
            client = PineClient(28012, timeout=1)

            def ownership():
                if process_identity() != (args.pid, args.start_ticks):
                    raise RuntimeError("owned process generation changed")
                verify_peer(28012, args.pid)
                if (client.query_string("uuid") != cache.UUID or client.query_string("id") != "NPUB31202"
                        or client.query_string("game-version") != "01.24" or client.status()["status"] != "running"):
                    raise RuntimeError("native executable/lifecycle changed")

            result = observe(client, source, ownership, args.account_key, args.target_key)
        except Exception as error:
            result = dict(status="refused", error_type=type(error).__name__, error=str(error))
        result.update(started=started, finished=time.time(), pid=args.pid, start_ticks=args.start_ticks,
                      source_sha256=args.source_sha256, read_only=True)
        json.dump(result, output, indent=2)
        output.write("\n")
        output.flush()
        os.fsync(output.fileno())
    print(json.dumps(dict(status=result["status"], output=str(args.output))))
    return 0 if result["status"] == "observed" else 2


if __name__ == "__main__":
    raise SystemExit(main())
