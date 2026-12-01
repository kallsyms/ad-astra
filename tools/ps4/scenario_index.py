#!/usr/bin/env python3
"""Export Orbis scenario bubble states and their scene and resource-list tags."""

import argparse
import json
from pathlib import Path
import struct

from activity_index import array
from map_names import destination_names


def u32(blob, offset):
    return struct.unpack_from("<I", blob, offset)[0]


def tag_file(directory, tag):
    matches = list(directory.glob(f"{tag:08x}_*.bin"))
    if len(matches) != 1:
        raise ValueError(f"extract tag {tag:08x} into {directory}")
    return matches[0].read_bytes()


def native_string(blob, pointer):
    offset = pointer + struct.unpack_from("<q", blob, pointer)[0]
    if offset < 0 or offset >= len(blob):
        raise ValueError("string outside scenario")
    return blob[offset:blob.index(0, offset)].decode("ascii")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("scenario", type=Path)
    parser.add_argument("entry_directory", type=Path, nargs="?")
    parser.add_argument("output", type=Path, nargs="?")
    parser.add_argument("--entry-tags", action="store_true", help="list the related tags for extraction")
    parser.add_argument("--destination", type=Path, help="optional native map root")
    parser.add_argument("--map-tags", type=Path, help="destination name table, scenario string bank and English tag")
    args = parser.parse_args()
    if bool(args.destination) != bool(args.map_tags):
        parser.error("supply both --destination and --map-tags")
    if not args.entry_tags and (args.entry_directory is None or args.output is None):
        parser.error("provide the extracted entry directory and output path, or use --entry-tags")
    blob = args.scenario.read_bytes()
    name = native_string(blob, 0x30)
    states = []
    for group in array(blob, 0x48, 0x8080060C, 24):
        bubble = u32(blob, group)
        for state_index, offset in enumerate(array(blob, group + 8, 0x808006A8, 60)):
            if u32(blob, offset + 48) != bubble:
                raise ValueError("scenario state does not name its owning bubble")
            entry_tag = u32(blob, offset + 52)
            if args.entry_tags:
                print(f"{entry_tag:08x}")
                continue
            entry = tag_file(args.entry_directory, entry_tag)
            if struct.unpack_from("<Q", entry)[0] != len(entry) or native_string(entry, 8) != name:
                raise ValueError("scene entry belongs to a different scenario")
            if u32(entry, 16) != u32(blob, 0x38):
                raise ValueError("scene entry scenario hash mismatch")
            states.append(dict(bubbleHash=f"{bubble:08x}", stateIndex=state_index,
                               stateHash=f"{u32(blob, offset + 4):08x}", public=bool(blob[offset + 12]),
                               mapBubble=u32(entry, 24), entryTag=f"{entry_tag:08x}",
                               resourceList=f"{u32(entry, 28):08x}"))
    if args.entry_tags:
        return
    if args.destination:
        names = destination_names(blob, args.destination.read_bytes(), lambda tag: tag_file(args.map_tags, tag))
        for state in states:
            identity = (state["mapBubble"], int(state["bubbleHash"], 16))
            if identity in names:
                state["displayName"], tag = names[identity]
                state["mapTag"] = f"{tag:08x}"
    result = dict(name=name, scenarioHash=f"{u32(blob, 0x38):08x}", states=states)
    args.output.write_text(json.dumps(result, indent=2) + "\n", encoding="utf-8")
    print(f"{name}: {len(states)} scenario states resolved to map bubble and resource list")


if __name__ == "__main__":
    main()
