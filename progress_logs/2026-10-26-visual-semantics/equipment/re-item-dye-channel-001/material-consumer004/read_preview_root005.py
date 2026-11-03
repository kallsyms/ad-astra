#!/usr/bin/env python3
"""Finite typed CUI preview-source snapshot. No calls, writes or controller input."""

import argparse
import hashlib
import json
from pathlib import Path
import struct
import time


MANAGER = 0x01B3A660
VTABLE = 0x013F2B40
METADATA = 0x018E6C90
PROVIDER_VTABLE = 0x013F2AC0
PROVIDER_METADATA = 0x018E6C70
HEADER_OFFSETS = (0, 8, 0x14, 0x18, 0x1C, 0x20, 0x24, 0x28, 0x2C)
MAX_BYTES = 192 * 1024


class ReadBudget:
    def __init__(self, client):
        self.client = client
        self.started = time.monotonic()
        self.bytes = 0
        self.held = {}

    def locations(self, addresses, hold=False):
        if (not 0 < len(addresses) <= 1024
                or any(a % 4 or not 0x10000 <= a <= 0xBFFFFFFC for a in addresses)):
            raise RuntimeError("bounded aligned guest address required")
        self.bytes += len(addresses) * 4
        if self.bytes > MAX_BYTES or time.monotonic() - self.started > 8:
            raise RuntimeError("finite read budget exceeded")
        values = self.client.read_many([("read32", address) for address in addresses])
        if len(values) != len(addresses):
            raise RuntimeError("incomplete read")
        if hold:
            for location, value in zip(addresses, values):
                if location in self.held and self.held[location] != value:
                    raise RuntimeError("object changed during snapshot")
                self.held[location] = value
        return values

    def words(self, address, count, hold=False):
        if not 0 < count <= 1024:
            raise RuntimeError("finite word count required")
        return self.locations([address + 4 * i for i in range(count)], hold)

    def header(self, address):
        # Retain only the source-qualified structural/header fields.
        values = self.locations([address + offset for offset in HEADER_OFFSETS], True)
        return dict(zip(HEADER_OFFSETS, values))

    def recheck(self):
        addresses = sorted(self.held)
        for offset in range(0, len(addresses), 256):
            batch = addresses[offset:offset + 256]
            self.bytes += 4 * len(batch)
            if self.bytes > MAX_BYTES or time.monotonic() - self.started > 8:
                raise RuntimeError("finite recheck budget exceeded")
            values = self.client.read_many([("read32", a) for a in batch])
            if values != [self.held[a] for a in batch]:
                raise RuntimeError("retained tree/object changed")


def snapshot(read, partial=None):
    if read.words(MANAGER + 0x880, 1, True)[0] >> 24 == 0:
        raise RuntimeError("CUI manager is not initialized")
    roots, candidates, visited = [], [], set()
    if partial is not None:
        partial.update(root_heads=roots, candidates=candidates)
    traversal = hashlib.sha256()

    def walk(component, parent, ancestry):
        if component in visited or len(visited) >= 2048 or len(ancestry) > 32:
            raise RuntimeError("duplicate component or finite tree cap exceeded")
        visited.add(component)
        header = read.header(component)
        if parent is not None and header[0x1C] != parent:
            raise RuntimeError("child ancestry changed")
        record = {"address": component, "header": {f"{k:x}": v for k, v in header.items()}}
        path = ancestry + [record]
        traversal.update(struct.pack(">10I", component, *header.values()))
        if header[0] == VTABLE and header[8] == METADATA:
            if len(candidates) >= 4:
                raise RuntimeError("more than four exact preview components")
            values = read.words(component, 0x128 // 4, True)
            candidate = {"path": path, "widget_address": component, "widget_words": values,
                         "scope": "Preview-source component only; not a final material receiver."}
            provider = values[0x94 // 4]
            if provider:
                provider_header = read.words(provider, 3, True)
                candidate["provider_header_words"] = provider_header
                if provider_header[0] == PROVIDER_VTABLE and provider_header[2] == PROVIDER_METADATA:
                    provider_words = read.words(provider, 0x5C // 4, True)
                    candidate.update(provider_address=provider, provider_words=provider_words)
                    payload = provider_words[0x54 // 4]
                    if payload:
                        payload_words = read.words(payload, 0x48 // 4, True)
                        candidate.update(payload_address=payload, payload_words=payload_words,
                                         output_identifier_word44=payload_words[0x44 // 4])
                        candidate["identifier_limit"] = "Opaque identifier; no entity/resource-handle interpretation."
                else:
                    candidate["provider_limit"] = "Exact source-qualified provider type differs; no payload followed."
            candidates.append(candidate)
        head = component + 0x28
        previous, current = head, header[0x28]
        siblings = set()
        while current != head:
            if current in siblings or len(siblings) >= 2048:
                raise RuntimeError("child-list cycle or cap exceeded")
            siblings.add(current)
            link = read.words(current, 2, True)
            if link[1] != previous:
                raise RuntimeError("child backlink changed")
            walk(current - 0x20, component, path)
            previous, current = current, link[0]
        if previous != header[0x2C]:
            raise RuntimeError("child-list tail mismatch")

    screens = set()
    for offset in (0x78, 0xA0):
        head = MANAGER + offset
        links = read.words(head, 2, True)
        roots.append({"head": head, "words": links})
        previous, current = head, links[0]
        while current != head:
            if current in screens or len(screens) >= 32:
                raise RuntimeError("screen cycle or finite screen cap exceeded")
            screens.add(current)
            node = read.words(current, 2, True)
            if node[1] != previous:
                raise RuntimeError("screen backlink changed")
            walk(current - 0x360, None, [])
            previous, current = current, node[0]
        if previous != links[1]:
            raise RuntimeError("screen-list tail mismatch")
    return {"root_heads": roots, "screens": len(screens), "components": len(visited),
            "traversal_header_sha256": traversal.hexdigest(), "candidates": candidates,
            "no_match_limit": "No matching component in this bounded tree is not a field non-use claim."}


def verify_source(read, source):
    for span in source["raw_spans"]:
        raw = bytes.fromhex(span["hex"])
        if len(raw) % 4 or hashlib.sha256(raw).hexdigest() != span["sha256"]:
            raise RuntimeError("invalid source span")
        actual = read.words(int(span["start"], 16), len(raw) // 4, True)
        if b"".join(struct.pack(">I", x) for x in actual) != raw:
            raise RuntimeError("native source instructions differ")


def main():
    from rpcs3ctl import PineClient
    from rpcs3_assist_probe import process_identity
    from rpcs3_transition_state import verify_peer

    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--source-sha256", required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if args.output.exists():
        raise RuntimeError("output already exists")
    source_bytes = args.source.read_bytes()
    if hashlib.sha256(source_bytes).hexdigest() != args.source_sha256:
        raise RuntimeError("source contract changed")
    source = json.loads(source_bytes)
    if source["source_elf_sha256"] != "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8":
        raise RuntimeError("wrong native source")
    client = PineClient(timeout=1)
    read = ReadBudget(client)

    def owner():
        if process_identity() != (args.pid, args.start_ticks):
            raise RuntimeError("owned process changed")
        verify_peer(28012, args.pid)
        state = client.snapshot()
        if (state["id"] != "NPUB31202" or state["game-version"] != "01.24"
                or state["uuid"] != "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
                or client.status()["status"] != "running"):
            raise RuntimeError("owned native runtime changed")

    result = {"time_unix": time.time(), "pid": args.pid, "start_ticks": args.start_ticks,
              "source_sha256": args.source_sha256, "writes": []}
    try:
        owner()
        verify_source(read, source)
        result.update(snapshot(read, result))
        read.recheck()
        owner()
        result["status"] = "stable_typed_preview_source_snapshot_only"
    except Exception as error:
        result.update(status="refused_diagnostic_only", refusal=str(error))
    result.update(guest_read_bytes=read.bytes, elapsed_seconds=time.monotonic() - read.started)
    with args.output.open("x") as stream:
        stream.write(json.dumps(result, indent=2) + "\n")
    # Raw payload words remain in the private evidence file, never stdout.
    print(json.dumps({"status": result["status"], "output": str(args.output),
                      "candidates": len(result.get("candidates", [])), "bytes": read.bytes}))


if __name__ == "__main__":
    main()
