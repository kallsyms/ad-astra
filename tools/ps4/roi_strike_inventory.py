#!/usr/bin/env python3
"""Inventory named strike nodes and qualify their native entry-category field.

The +a4 alignment is checked against independent story/social/cinematic/patrol
categories and the ordinary strike cohort. Equal activity names do not alias
different scenario symbols or recover encounter mechanics.
"""

import argparse
from collections import defaultdict
import csv
import hashlib
import json
from pathlib import Path
import struct

if __package__:
    from .activity_index import array
else:
    from activity_index import array


NAMES = {"The Wretched Eye", "Sepiks Perfected", "The Abomination Heist", "The Shadow Thief", "The Nexus"}
CONTROLS = {
    1686739444: 0x648999F4,  # Story.
    1589650888: 0x5EC025C8,  # Social.
    1299744814: 0x4D78882E,  # Cinematic.
    3497767639: 0x71AEC1DC,  # Patrol's independently observed descriptor field.
    4110605575: 0xB9D966E7,  # Ordinary strike's independently observed field.
}


def inventory(blob, public_rows):
    pointers = list(array(blob, 8, 0x808018A7, 16))
    if len(pointers) != len(public_rows):
        raise ValueError("public node CSV and installed Director have different lengths")
    nodes, controls = [], defaultdict(list)
    for index, (at, public) in enumerate(zip(pointers, public_rows)):
        activity, zero, delta = struct.unpack_from("<IIq", blob, at)
        descriptor = at + 8 + delta
        if zero or descriptor < 4 or descriptor + 0xB0 > len(blob):
            raise ValueError("invalid native activity descriptor extent")
        if struct.unpack_from("<I", blob, descriptor - 4)[0] != 0x8080181E:
            raise ValueError("unexpected native activity descriptor class")
        if int(public["contentIndex"]) != index or int(public["activityHash"]) != activity:
            raise ValueError("public hash is not the native pointed descriptor identity")
        category = struct.unpack_from("<I", blob, descriptor + 0xA4)[0]
        activity_type = int(public["activityTypeHash"])
        if activity_type in CONTROLS:
            if category != CONTROLS[activity_type]:
                raise ValueError("native +a4 category contradicts independent category control")
            controls[activity_type].append(dict(index=index, hash=activity, descriptorOffset=descriptor))
        if public["activityName"] not in NAMES:
            continue
        field = descriptor + 0x58
        start = field + struct.unpack_from("<q", blob, field)[0]
        if start < 0 or start >= len(blob):
            raise ValueError("native scenario symbol outside Director")
        end = blob.find(b"\0", start, min(start + 256, len(blob)))
        if end < 0:
            raise ValueError("unterminated native scenario symbol")
        symbol = blob[start:end].decode("ascii")
        nodes.append(dict(contentIndex=index, activityHash=activity, activityTypeHash=activity_type,
                          destinationHash=int(public["destinationHash"]), activityName=public["activityName"],
                          descriptorOffset=descriptor, scenarioSymbol=symbol,
                          initialVariablesTag=f"{struct.unpack_from('<I', blob, descriptor + 0x88)[0]:08x}",
                          entryCategory=f"{category:08x}"))
    if set(controls) != CONTROLS.keys():
        raise ValueError("missing independent native category cohort")
    return dict(version=1, source="installed active Director80a63a73 and public English activity-name CSV",
                scope="Node identity inventory; same name does not prove encounter or script parity.",
                directorSHA256=hashlib.sha256(blob).hexdigest(), directorTag="80a63a73",
                categoryFieldNativeOffset=0xA4,
                categoryControls=[dict(activityTypeHash=kind, expected=f"{CONTROLS[kind]:08x}",
                                       count=len(rows), examples=rows[:3]) for kind, rows in sorted(controls.items())],
                nodes=nodes)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("nodes", type=Path)
    parser.add_argument("activities", type=Path, help="native joined activity_index.py CSV")
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    with args.activities.open() as handle:
        rows = list(csv.DictReader(handle))
    result = inventory(args.nodes.read_bytes(), rows)
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(f"{len(result['nodes'])} named nodes; five independent entry-category cohorts verified")


if __name__ == "__main__":
    main()
