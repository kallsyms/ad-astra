"""Read one exact resource1/class1 profile; no native calls, input or writes."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import struct
import time

import read_received_compact022 as cache

PROFILE_SOURCE = "611e55b3c09c493b18ae20b8713ea44ca8324c54dd3672d8cbbdc80d45674541"
cache.MAX_READ_BYTES = 32768


def source_guards(reader, profile, manager):
    labels = ("class_comparisons_before_kind_dispatch", "type1_slots",
              "actual_type1_slot1_model_lookup", "profile_build_and_display_model_reads")
    spans = [next(row for row in profile["spans"] if row["role"] == label)
             for label in labels]
    spans.append(next(row for row in manager["spans"] if row["label"] == "resource getter"))
    for span in spans:
        start = int(span["start"], 16)
        raw = bytes.fromhex(span["raw_hex"])
        words = reader.many([("read32", address) for address in range(start, start + len(raw), 4)])
        if b"".join(struct.pack(">I", word) for word in words) != raw:
            raise RuntimeError("registered profile lookup code differs")


def snapshot(reader, target):
    manager = reader.word(0x01AD5FA4)
    cache.address(manager, 0x49478, 4)
    descriptor = manager + 0x49398 + 0x60 + 0x10
    locations = [("read32", descriptor + index) for index in range(0, 16, 4)]
    header = reader.many(locations)
    offset, count_word, stride, schema = header
    count = struct.unpack(">h", struct.pack(">H", count_word & 0xFFFF))[0]
    reader.descriptor_observations.append(dict(manager=manager, descriptor=descriptor,
                                               descriptor_words=header))
    # The row bound limits this read; it is not a claim about native capacity.
    if offset == 0xFFFFFFFF or not 1 <= count <= 64 or stride != 0x1438 or schema != 0x808017A5:
        raise RuntimeError("profile descriptor offset/count/stride/schema differs")
    rows = (manager + 0x40A0 + offset) & 0xFFFFFFFF
    cache.address(rows, count * stride, 8)
    key_locations = [("read64", rows + index * stride) for index in range(count)]
    keys = reader.many(key_locations)
    matches = [index for index, key in enumerate(keys) if key == target]
    if len(matches) != 1:
        raise RuntimeError("exact profile character key is not unique")
    row = rows + matches[0] * stride
    raw = b"".join(struct.pack(">I", word) for word in
                   reader.many([("read32", row + index) for index in range(0, stride, 4)]))
    if int.from_bytes(raw[:8], "big") != target:
        raise RuntimeError("profile key changed during read")
    if (reader.many(key_locations) != keys or reader.many(locations) != header
            or reader.word(0x01AD5FA4) != manager):
        raise RuntimeError("profile manager/descriptor/key array changed during read")
    return dict(manager=manager, descriptor=descriptor, descriptor_words=header,
                row=row, target_key=f"{target:016x}", row_hex=raw.hex(),
                identity_bytes=list(raw[8:11]),
                integer_level=struct.unpack_from(">i", raw, 0xB60)[0],
                build_scalar04=struct.unpack_from(">f", raw, 0xB64)[0],
                build_scalar08=struct.unpack_from(">f", raw, 0xB68)[0],
                light=struct.unpack_from(">f", raw, 0xB6C)[0])


def observe(client, profile, manager, ownership, target):
    ownership()
    reader = cache.Reader(client, seconds=4)
    source_guards(reader, profile, manager)
    first = snapshot(reader, target)
    second = snapshot(reader, target)
    source_guards(reader, profile, manager)
    ownership()
    if first != second:
        raise RuntimeError("profile changed across complete observations")
    return dict(status="observed", native=second, guest_read_bytes=reader.bytes,
                limits="Non-atomic received profile snapshot; no sampled request PC, compact-source or widget claim")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--target-key", type=lambda value: int(value, 16), required=True)
    parser.add_argument("--profile-source", type=Path, required=True)
    parser.add_argument("--manager-source", type=Path, required=True)
    parser.add_argument("--manager-source-sha256", required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    assert args.pid > 0 and args.start_ticks > 0 and 0 < args.target_key < 1 << 64
    profile_bytes, manager_bytes = args.profile_source.read_bytes(), args.manager_source.read_bytes()
    assert hashlib.sha256(profile_bytes).hexdigest() == PROFILE_SOURCE
    assert hashlib.sha256(manager_bytes).hexdigest() == args.manager_source_sha256
    profile, manager = json.loads(profile_bytes), json.loads(manager_bytes)
    assert profile["id"] == "peer-profile-type1-native-source433"
    assert manager["id"] == "P27-kind6-provider031"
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

            result = observe(client, profile, manager, ownership, args.target_key)
        except Exception as error:
            result = dict(status="refused", error_type=type(error).__name__, error=str(error))
        result.update(started=started, finished=time.time(), pid=args.pid, start_ticks=args.start_ticks,
                      profile_source_sha256=PROFILE_SOURCE, manager_source_sha256=args.manager_source_sha256,
                      read_only=True)
        json.dump(result, output, indent=2)
        output.write("\n")
        output.flush()
        os.fsync(output.fileno())
    print(json.dumps(dict(status=result["status"], output=str(args.output))))
    return 0 if result["status"] == "observed" else 2


if __name__ == "__main__":
    raise SystemExit(main())
