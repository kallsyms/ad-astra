#!/usr/bin/env python3
"""Read exact named preview components through qualified screen collections."""

import argparse
from collections import Counter
import hashlib
import json
from pathlib import Path
import time

from read_preview_root005 import (
    MANAGER, VTABLE, METADATA, PROVIDER_VTABLE, PROVIDER_METADATA,
    ReadBudget, verify_source,
)


NAME = 0x2DBB28AC
SCREEN_VTABLE = 0x013EF568
SCREEN_METADATA = 0x018E62B0


def named_snapshot(read, partial=None, expected_programs=()):
    result = partial if partial is not None else {}
    result.update(screen_count=0, collection_count=0, named_entry_visits=0,
                  roots=[], candidates=[])
    if read.words(MANAGER + 0x880, 1, True)[0] >> 24 == 0:
        raise RuntimeError("CUI manager not initialized")
    seen_screens, captured_widgets = set(), set()
    for offset in (0x78, 0xA0):
        head = MANAGER + offset
        first, last = read.words(head, 2, True)
        current, previous = first, head
        while current != head:
            if current in seen_screens or result["screen_count"] >= 16:
                raise RuntimeError("screen list cycle or cap")
            seen_screens.add(current)
            next_node, backlink = read.words(current, 2, True)
            if backlink != previous:
                raise RuntimeError("screen backlink changed")
            screen = current - 0x360
            vtable, _, metadata = read.words(screen, 3, True)
            if (vtable, metadata) != (SCREEN_VTABLE, SCREEN_METADATA):
                raise RuntimeError("screen type lacks qualified collection edge")
            collection = read.words(screen + 0x34, 1, True)[0]
            root = {"screen": screen, "head": head, "collections": []}
            result["roots"].append(root)
            result["screen_count"] += 1
            seen_collections = set()
            while collection:
                if collection in seen_collections or len(seen_collections) >= 4:
                    raise RuntimeError("collection parent cycle or cap")
                seen_collections.add(collection)
                parent = read.words(collection + 8, 1, True)[0]
                data = read.words(collection + 0x4C, 1, True)[0]
                count = read.words(collection + 0x54, 1, True)[0]
                if count > 512 or result["named_entry_visits"] + count > 2048:
                    raise RuntimeError("named entry count exceeds finite contract")
                entries = read.words(data, count, True) if count else []
                names = read.locations([pointer + 0x14 for pointer in entries], True) if count else []
                result["named_entry_visits"] += count
                result["collection_count"] += 1
                row = {"address": collection, "parent": parent, "data": data,
                       "count": count, "entries": entries, "names": names}
                root["collections"].append(row)
                for pointer, name in zip(entries, names):
                    if name != NAME or pointer in captured_widgets:
                        continue
                    if len(captured_widgets) >= 4:
                        raise RuntimeError("exact named preview candidate cap")
                    candidate_header = read.words(pointer, 3, True)
                    if (candidate_header[0], candidate_header[2]) != (VTABLE, METADATA):
                        raise RuntimeError("preview name has a different native type")
                    captured_widgets.add(pointer)
                    words = read.words(pointer, 0x128 // 4, True)
                    candidate = {"screen": screen, "collection": collection,
                                 "widget_address": pointer, "widget_words": words,
                                 "name_hash": f"{NAME:08x}"}
                    result["candidates"].append(candidate)
                collection = parent
            expected_names = {item["name_hash"] for program in expected_programs
                              for item in program["components"]}
            observed, seen_objects = Counter(), set()
            for collection_row in root["collections"]:
                for pointer, name in zip(collection_row["entries"], collection_row["names"]):
                    if name not in expected_names or pointer in seen_objects:
                        continue
                    seen_objects.add(pointer)
                    descriptor = read.words(pointer + 8, 1, True)[0]
                    high, low = read.words(descriptor + 8, 2, True)
                    observed[(name, f"{high:08x}{low:08x}")] += 1
            matches = []
            for program in expected_programs:
                required = Counter((item["name_hash"], item["uid"])
                                   for item in program["components"])
                if not required - observed:
                    matches.append(program["tag"])
            root["matching_complete_local_component_signatures"] = matches
            for candidate in result["candidates"]:
                if candidate["screen"] != screen:
                    continue
                if len(matches) != 1:
                    candidate["program_limit"] = "No unique complete authored local signature; no provider followed."
                    continue
                candidate["matching_authored_program"] = matches[0]
                provider = candidate["widget_words"][0x94 // 4]
                if provider:
                    header = read.words(provider, 3, True)
                    candidate["provider_header_words"] = header
                    if (header[0], header[2]) == (PROVIDER_VTABLE, PROVIDER_METADATA):
                        provider_words = read.words(provider, 0x5C // 4, True)
                        candidate.update(provider_address=provider, provider_words=provider_words)
                        payload = provider_words[0x54 // 4]
                        if payload:
                            payload_words = read.words(payload, 0x48 // 4, True)
                            candidate.update(payload_address=payload, payload_words=payload_words,
                                             output_identifier_word44=payload_words[0x44 // 4])
                    else:
                        candidate["provider_limit"] = "Different type; no payload followed."
            previous, current = current, next_node
        if previous != last:
            raise RuntimeError("screen tail changed")
    return result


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
    data = args.source.read_bytes()
    if hashlib.sha256(data).hexdigest() != args.source_sha256 or args.output.exists():
        raise RuntimeError("exact source and new output required")
    source = json.loads(data)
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
            raise RuntimeError("native lifecycle changed")

    result = {"time_unix": time.time(), "pid": args.pid, "start_ticks": args.start_ticks,
              "source_sha256": args.source_sha256, "writes": []}
    try:
        owner()
        verify_source(read, source)
        named_snapshot(read, result, source["authored_programs"])
        read.recheck()
        owner()
        result["status"] = "stable_typed_named_preview_snapshot_only"
    except Exception as error:
        result.update(status="refused_diagnostic_only", refusal=str(error))
    result.update(guest_read_bytes=read.bytes, elapsed_seconds=time.monotonic() - read.started)
    with args.output.open("x") as stream:
        stream.write(json.dumps(result, indent=2) + "\n")
    print(json.dumps({key: result.get(key) for key in
                      ("status", "screen_count", "collection_count", "named_entry_visits", "guest_read_bytes")}))


if __name__ == "__main__":
    main()
