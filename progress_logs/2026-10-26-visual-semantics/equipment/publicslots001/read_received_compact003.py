#!/usr/bin/env python3
"""Read one exact received compact row from at most256 typed keys (12KiB cap)."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import struct
import sys
import time

FIXTURE_SHA256 = "b09177307189399419090e248a8a6fa2f97f675ec17bd81cde6e9227f066f587"
RUNTIME_SHA256 = "fe2b034f1315a1bb62523b91cf4f9fd8d81fdee1e04b03eca78029840087a12a"
UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
OBSERVER = 0x200000010EF35EC8
TARGET = 0x200000000EF35EC8
MAX_READ_BYTES = 12288


def load_source(path):
    blob = path.read_bytes()
    if hashlib.sha256(blob).hexdigest() != FIXTURE_SHA256:
        raise ValueError("unqualified static native source fixture")
    return json.loads(blob)


def address(value, size, alignment):
    if value % alignment or not 0x10000 <= value <= 0xC0000000 - size:
        raise RuntimeError("unaligned or unsupported guest address extent")
    return value


class CacheReadRefusal(RuntimeError):
    def __init__(self, cause, diagnostics):
        super().__init__(str(cause))
        self.diagnostics = diagnostics


class Reader:
    def __init__(self, client, seconds=2):
        self.client = client
        self.deadline = time.monotonic() + seconds
        self.bytes = 0
        self.descriptor_observations = []

    def many(self, requests):
        sizes = {"read32": 4, "read64": 8}
        for kind, location in requests:
            address(location, sizes[kind], sizes[kind])
        size = sum(sizes[kind] for kind, _ in requests)
        if self.bytes + size > MAX_READ_BYTES or time.monotonic() > self.deadline:
            raise RuntimeError("bounded cache read budget/deadline exceeded")
        self.bytes += size
        values = self.client.read_many(requests)
        if len(values) != len(requests) or time.monotonic() > self.deadline:
            raise RuntimeError("incomplete or expired PINE cache read")
        return values

    def word(self, location):
        value, = self.many([("read32", location)])
        return value


def verify_source(reader, source):
    for window in source["code_windows"]:
        start = int(window["start"], 16)
        stop = int(window["stop"], 16)
        words = reader.many([("read32", p) for p in range(start, stop, 4)])
        raw = b"".join(struct.pack(">I", word) for word in words)
        if raw.hex() != window["hex"] or hashlib.sha256(raw).hexdigest() != window["sha256"]:
            raise RuntimeError("native resource lookup/getter code differs")
    declarations = source["schema_words"]
    actual = reader.many([("read32", int(row["address"], 16)) for row in declarations])
    if actual != [row["value"] for row in declarations]:
        raise RuntimeError("compact/display native schema declaration differs")


def snapshot(reader):
    manager = reader.word(0x01AD5FA4)  # Qualified 0047c1a0 getter.
    address(manager, 0x49478, 4)
    descriptor = manager + 0x49398 + 2 * 0x60 + 1 * 0x10
    locations = [("read32", descriptor + i) for i in range(0, 16, 4)]
    header = reader.many(locations)
    offset, count_word, stride, opaque = header
    count = struct.unpack(">h", struct.pack(">H", count_word & 0xFFFF))[0]
    # Preserve only words already read under the initial owner/source guards.
    # These are refusal diagnostics, not a qualified received-cache observation.
    reader.descriptor_observations.append(dict(
        manager=manager, descriptor=descriptor, descriptor_words=list(header),
        relative_offset_raw=offset, count_signed16=count, stride_raw=stride))
    if offset == 0xFFFFFFFF or not 1 <= count <= 256 or stride != 0x30:
        raise RuntimeError("unsupported compact descriptor offset/count/stride")
    # Match native 32-bit addition, including a negative relative offset.
    rows = (manager + 0x40A0 + offset) & 0xFFFFFFFF
    address(rows, (count - 1) * stride + stride, 8)
    key_locations = [("read64", rows + index * stride) for index in range(count)]
    keys = reader.many(key_locations)
    target = [index for index, key in enumerate(keys) if key == TARGET]
    # Self-page delivery does not establish a retained self row in this cache.
    # These indices are informational; process/socket/source checks own the read.
    observer = [index for index, key in enumerate(keys) if key == OBSERVER]
    if len(target) != 1:
        raise RuntimeError("exact target cached key is not unique")
    index, = target
    row = rows + index * stride
    words = reader.many([("read32", row + i) for i in range(0, stride, 4)])
    raw = b"".join(struct.pack(">I", word) for word in words)
    if struct.unpack_from(">Q", raw)[0] != TARGET:
        raise RuntimeError("target row changed while reading")
    if (reader.many(key_locations) != keys or reader.many(locations) != header
            or reader.word(0x01AD5FA4) != manager):
        raise RuntimeError("compact manager/descriptor/key array changed within read")
    return dict(manager=manager, descriptor=descriptor, descriptor_words=header,
                descriptor_opaque_word=opaque, rows=rows, stride=stride, count=count,
                target_index=index, observer_indices=observer, row=row,
                target_key=f"{TARGET:016x}", observer_key=f"{OBSERVER:016x}",
                keys_sha256=hashlib.sha256(b"".join(struct.pack(">Q", key) for key in keys)).hexdigest(),
                row_hex=raw.hex(), activity_raw=struct.unpack_from(">h", raw, 8)[0],
                class_raw=struct.unpack_from(">b", raw, 10)[0],
                level_raw=struct.unpack_from(">i", raw, 12)[0],
                light_raw=struct.unpack_from(">i", raw, 16)[0])


def observe(client, source, ownership):
    ownership()
    reader = Reader(client)
    verify_source(reader, source)
    checks = dict(initial_owner=True, initial_source=True,
                  final_source=False, final_owner=False)
    try:
        first = snapshot(reader)
        second = snapshot(reader)
        verify_source(reader, source)
        checks["final_source"] = True
        ownership()
        checks["final_owner"] = True
        if first != second:
            raise RuntimeError("received compact row changed across observations")
    except Exception as error:
        diagnostics = dict(
            checks_completed=checks,
            descriptor_observations=reader.descriptor_observations,
            guest_read_bytes=reader.bytes,
            cause_type=type(error).__name__,
            limits="Already-read words only; final guards may be incomplete; no received-cache or UI qualification")
        raise CacheReadRefusal(error, diagnostics) from error
    return dict(status="observed", native=second, guest_read_bytes=reader.bytes,
                limits="Read-only received-cache candidate, not a tooltip or gameplay effect witness")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--source-fixture", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if args.pid <= 0 or args.start_ticks <= 0:
        parser.error("positive actual PID/start ticks required")
    source = load_source(args.source_fixture)
    # Evidence path must be exclusive and writable before any PINE operation.
    with args.output.open("x") as output:
        started = time.time()
        try:
            sys.path.insert(0, "/run/tools")
            from rpcs3_assist_probe import process_identity
            from rpcs3_transition_state import verify_peer
            from rpcs3ctl import PineClient

            def ownership():
                if process_identity() != (args.pid, args.start_ticks):
                    raise RuntimeError("tracked owned RPCS3 PID/start changed")
                verify_peer(28012, args.pid)
                if (client.query_string("id") != "NPUB31202"
                        or client.query_string("game-version") != "01.24"
                        or client.query_string("uuid") != UUID
                        or client.status()["status"] != "running"):
                    raise RuntimeError("owned native executable/lifecycle changed")

            # Check process identity before opening any PINE connection.
            if process_identity() != (args.pid, args.start_ticks):
                raise RuntimeError("tracked owned RPCS3 PID/start differs")
            with Path(f"/proc/{args.pid}/exe").open("rb") as executable:
                if hashlib.file_digest(executable, "sha256").hexdigest() != RUNTIME_SHA256:
                    raise RuntimeError("owned emulator executable hash differs")
            client = PineClient(28012, timeout=0.5)
            result = observe(client, source, ownership)
        except Exception as error:
            result = dict(status="refused", error_type=type(error).__name__, error=str(error),
                          limits="No native calls, writes, input, retry or semantic promotion")
            if isinstance(error, CacheReadRefusal):
                result["refusal_diagnostics"] = error.diagnostics
        result.update(started=started, finished=time.time(), pid=args.pid,
                      start_ticks=args.start_ticks, source_fixture_sha256=FIXTURE_SHA256)
        json.dump(result, output, indent=2)
        output.write("\n")
        output.flush()
        os.fsync(output.fileno())
    print(json.dumps(dict(output=str(args.output), status=result["status"])))
    return 0 if result["status"] == "observed" else 2


if __name__ == "__main__":
    raise SystemExit(main())
