#!/usr/bin/env python3
"""Read trace-derived remote-contact data; never scan, call or write the guest."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import struct
import sys
import time

SOURCE_SHA256 = "59c1b46048c1d487b9943554d260c30ab242399f74156cb1aaa3b5be264771a8"
RUNTIME_SHA256 = "fe2b034f1315a1bb62523b91cf4f9fd8d81fdee1e04b03eca78029840087a12a"
UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
PROVIDER_PC = 0x0088ADA4
GETTER_PC = 0x00F5A700
CONTROL_PC = 0x000F7CF8
ACCOUNT = 0x4000000007BAD13F
CHARACTER = 0x200000000EF35EC8
MAX_BYTES = 8192


def pointer(address, size=4, alignment=4):
    if address % alignment or not 0x10000 <= address <= 0xC0000000 - size:
        raise RuntimeError("unsupported guest pointer/extent")
    return address


class Reader:
    def __init__(self, client):
        self.client = client
        self.deadline = time.monotonic() + 3
        self.bytes = 0

    def many(self, requests):
        for kind, address in requests:
            pointer(address, {"read32": 4, "read64": 8}[kind], {"read32": 4, "read64": 8}[kind])
        size = sum({"read32": 4, "read64": 8}[kind] for kind, _ in requests)
        if self.bytes + size > MAX_BYTES or time.monotonic() > self.deadline:
            raise RuntimeError("bounded read budget/deadline exceeded")
        self.bytes += size
        values = self.client.read_many(requests)
        if len(values) != len(requests) or time.monotonic() > self.deadline:
            raise RuntimeError("incomplete or expired PINE read")
        return values

    def word(self, address):
        return self.many([("read32", address)])[0]

    def quad(self, address):
        return self.many([("read64", address)])[0]

    def words(self, address, size):
        return self.many([("read32", address + offset) for offset in range(0, size, 4)])


def load_source(path):
    blob = path.read_bytes()
    if hashlib.sha256(blob).hexdigest() != SOURCE_SHA256:
        raise ValueError("unqualified static source fixture")
    return json.loads(blob)


def verify_source(reader, source):
    for window in source["code_windows"] + source["schema_windows"]:
        start, stop = int(window["start"], 16), int(window["stop"], 16)
        raw = b"".join(struct.pack(">I", value) for value in reader.words(start, stop - start))
        if raw.hex() != window["hex"] or hashlib.sha256(raw).hexdigest() != window["sha256"]:
            raise RuntimeError("native getter/provider or schema source differs")
    if reader.quad(0x018E7458) != 0xFAE11F289BC18BA9:
        raise RuntimeError("contact subclass UID differs")


def trace_window(before, after):
    from extract_rsp_trace_object import parse_hits, trace_response

    def parse(path):
        result = {}
        for pc in (PROVIDER_PC, GETTER_PC):
            response = trace_response(path, pc)
            first = response.split("|", 1)[0]
            if not first.startswith("counts;"):
                raise ValueError("trace capability/count reply missing")
            counts = {}
            for entry in first.split(";")[1:]:
                key, value = entry.split("=", 1)
                counts[int(key, 16)] = int(value)
            if set(counts) != {CONTROL_PC, PROVIDER_PC, GETTER_PC} or any(v < 0 for v in counts.values()):
                raise ValueError("unexpected active tracepoint set/counts")
            if counts[CONTROL_PC] <= 0:
                raise ValueError("positive execution control missing")
            hits = [values for values, _ in parse_hits(response, pc)]
            if len(hits) > 16:
                raise ValueError("trace hit limit exceeded")
            result[pc] = dict(count=counts[pc], hits=hits, control_count=counts[CONTROL_PC])
        return result

    first, last = parse(before), parse(after)
    for pc in (PROVIDER_PC, GETTER_PC):
        if last[pc]["control_count"] < first[pc]["control_count"]:
            raise ValueError("positive control reset across target window")
        if last[pc]["count"] <= first[pc]["count"] or not last[pc]["hits"]:
            raise ValueError("no new getter/provider hits in the owned hover window")
    for hit in last[PROVIDER_PC]["hits"]:
        if not all(name in hit for name in ("r24", "r27", "r28")):
            raise ValueError("provider registers missing")
    if any("r3" not in hit for hit in last[GETTER_PC]["hits"]):
        raise ValueError("getter receiver register missing")
    return last


def signed32(value):
    return struct.unpack(">i", struct.pack(">I", value))[0]


def record_snapshot(reader, window, diagnostics):
    candidates = sorted({hit["r24"] - 0x118 for hit in window[PROVIDER_PC]["hits"]})
    if not 1 <= len(candidates) <= 8:
        raise RuntimeError("unsupported provider candidate count")
    getter_data = {hit["r3"] for hit in window[GETTER_PC]["hits"]}
    targets = []
    for widget in candidates:
        pointer(widget, 0x2B8, 8)
        vtable, metadata, descriptor = reader.many([
            ("read32", widget), ("read32", widget + 8), ("read32", widget + 0x50)])
        if (vtable, metadata, descriptor) != (0x013F6050, 0x018E7450, 0x01C62EA8):
            diagnostics.append(dict(widget=widget, class_header=[vtable, metadata, descriptor],
                                    disposition="other source context; no alternate offset tried"))
            continue
        account, character = reader.many([("read64", widget + 0xA8), ("read64", widget + 0xB0)])
        if (account, character) != (ACCOUNT, CHARACTER):
            diagnostics.append(dict(widget=widget, account=f"{account:016x}",
                                    character=f"{character:016x}", disposition="different exact tuple"))
            continue
        if widget + 0x120 not in getter_data:
            diagnostics.append(dict(widget=widget, disposition="target provider has no matched member9 getter"))
            continue
        selector, observer_selector, data_vtable, name_hash, light, level = reader.many([
            ("read32", widget + 0xB8), ("read32", widget + 0x118),
            ("read32", widget + 0x120), ("read32", widget + 0x14),
            ("read32", widget + 0x228), ("read32", widget + 0x230)])
        if observer_selector != widget + 0xA8 or data_vtable != 0x013F4BB8:
            raise RuntimeError("matched target observer/data ownership differs")
        discriminator = struct.unpack(">b", bytes([selector >> 24]))[0]
        if discriminator != 2:
            raise RuntimeError("target selected source is not the qualified compact discriminator2")
        hits = [hit for hit in window[PROVIDER_PC]["hits"] if hit["r24"] == widget + 0x118]
        providers = {(hit["r27"], hit["r28"]) for hit in hits}
        if len(providers) != 1:
            raise RuntimeError("target provider pointers changed within trace window")
        preferred, compact = providers.pop()
        pointer(compact, 0x30, 8)
        if reader.quad(compact) != CHARACTER:
            raise RuntimeError("trace-selected compact character key differs")
        compact_values = reader.words(compact + 0xC, 8)
        raw_preferred = None
        if preferred:
            pointer(preferred, 0x908, 8)
            if reader.quad(preferred) != CHARACTER:
                raise RuntimeError("trace-preferred type0 character key differs")
            build = reader.words(preferred + 0x30, 16)
            stats = reader.words(preferred + 0x6F8, 128)
            raw_preferred = dict(address=preferred, build_words=build, stat_words=stats,
                                 limits="Configured stat selector numeric identity is not assigned")
        targets.append(dict(widget=widget, instance_name_hash=f"{name_hash:08x}",
                            account=f"{account:016x}", character=f"{character:016x}",
                            discriminator=discriminator, contact_integer=signed32(light),
                            contact_level=signed32(level), compact_address=compact,
                            compact_level=signed32(compact_values[0]),
                            compact_light=signed32(compact_values[1]), preferred=raw_preferred,
                            provider_branch="raw-type0" if preferred else "compact-fallback"))
    if len(targets) != 1:
        raise RuntimeError(f"expected one getter-matched remote widget, found{len(targets)}")
    return targets[0]


def observe(client, source, window, ownership):
    ownership()
    reader = Reader(client)
    diagnostics = []
    verify_source(reader, source)
    try:
        first = record_snapshot(reader, window, diagnostics)
        second = record_snapshot(reader, window, diagnostics)
        if first != second:
            raise RuntimeError("target contact/provider changed across snapshots")
        verify_source(reader, source)
        ownership()
    except Exception as error:
        error.diagnostics = dict(candidates=diagnostics, requested_guest_bytes=reader.bytes)
        raise
    return dict(status="observed", native=second, requested_guest_bytes=reader.bytes,
                limits="Read-only source/provider observation; final text sink or visual causality is not inferred")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--before-trace", type=Path, required=True)
    parser.add_argument("--after-trace", type=Path, required=True)
    parser.add_argument("--readiness", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if args.pid <= 0 or args.start_ticks <= 0:
        parser.error("positive current process identity required")
    source = load_source(args.source)
    sys.path.insert(0, "/run/tools")
    with args.output.open("x") as output:
        started = time.time()
        try:
            readiness = json.loads(args.readiness.read_bytes())
            if (readiness.get("status") != "captured" or readiness.get("phase") != "counts"
                    or not readiness.get("previous_sha256")
                    or readiness.get("runtime_sha256") != RUNTIME_SHA256
                    or readiness.get("mode") != "observer PPU Interpreter (static); SPU Recompiler (LLVM)"
                    or (readiness.get("pid"), readiness.get("start_ticks")) != (args.pid, args.start_ticks)
                    or readiness.get("actual_arm_success") != ["000f7cf8", "0088ada4", "00f5a700"]
                    or readiness.get("counts", {}).get("000f7cf8", 0) <= 0):
                raise RuntimeError("same-owner positive/continuous readiness proof required")
            window = trace_window(args.before_trace, args.after_trace)
            if any(value["control_count"] < readiness["counts"]["000f7cf8"] for value in window.values()):
                raise RuntimeError("positive control reset after readiness")
            from rpcs3_assist_probe import process_identity
            from rpcs3_transition_state import verify_peer
            from rpcs3ctl import PineClient

            if process_identity() != (args.pid, args.start_ticks):
                raise RuntimeError("owned process identity differs before PINE")
            with Path(f"/proc/{args.pid}/exe").open("rb") as executable:
                if hashlib.file_digest(executable, "sha256").hexdigest() != RUNTIME_SHA256:
                    raise RuntimeError("owned runtime hash differs")
            client = PineClient(28012, timeout=0.5)

            def ownership():
                if process_identity() != (args.pid, args.start_ticks):
                    raise RuntimeError("owned process token changed")
                verify_peer(28012, args.pid)
                if (client.query_string("id") != "NPUB31202"
                        or client.query_string("game-version") != "01.24"
                        or client.query_string("uuid") != UUID
                        or client.status()["status"] != "running"):
                    raise RuntimeError("owned native identity/lifecycle changed")

            result = observe(client, source, window, ownership)
        except Exception as error:
            result = dict(status="refused", error=str(error), error_type=type(error).__name__,
                          diagnostics=getattr(error, "diagnostics", None))
        result.update(started=started, finished=time.time(), pid=args.pid,
                      mode="observer PPU Interpreter (static); SPU Recompiler (LLVM)",
                      start_ticks=args.start_ticks, source_sha256=SOURCE_SHA256,
                      before_trace_sha256=hashlib.sha256(args.before_trace.read_bytes()).hexdigest(),
                      after_trace_sha256=hashlib.sha256(args.after_trace.read_bytes()).hexdigest(),
                      readiness_sha256=hashlib.sha256(args.readiness.read_bytes()).hexdigest())
        json.dump(result, output, indent=2)
        output.write("\n")
        output.flush()
        os.fsync(output.fileno())
    print(json.dumps(dict(output=str(args.output), status=result["status"])))
    return 0 if result["status"] == "observed" else 2


if __name__ == "__main__":
    raise SystemExit(main())
