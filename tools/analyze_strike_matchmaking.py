#!/usr/bin/env python3
"""Summarize strike searches in decrypted BAP captures without exposing peer keys.

Run ps3_decrypt_capture.py first when a capture has no decrypted BAP file.
Activity hash identifies the selected difficulty variant; field 2 is its type.
"""
from __future__ import annotations
import argparse
import json
from pathlib import Path

from analyze_bap_activity_launches import parse_proto_fields, varint_field, bytes_field
from diff_bap_capture import load_frames


def summarize(path: Path) -> list[dict]:
    searches = []
    active = {}
    for frame in load_frames(path):
        if frame.id == 0x2A:
            fields = parse_proto_fields(frame.payload)
            subtype = varint_field(fields, 2)
            if subtype is None:
                continue
            if subtype.value == 4:
                active.pop(frame.conn_index, None)
                selection = bytes_field(fields, 11)
                if selection is None or not selection.body:
                    continue
                selected = parse_proto_fields(selection.body)
                activity = varint_field(selected, 1)
                kind = varint_field(selected, 2)
                if activity is None or kind is None or kind.value != 4110605575:
                    continue
                entry = {
                    "capture": str(path), "connection": frame.conn_index,
                    "selection_frame": frame.frame_order,
                    "activity_hash": activity.value, "activity_type_hash": kind.value,
                    "selection_hex": selection.body.hex(), "started_at": frame.frame_ts,
                    "search_polls_seconds": [], "peer_publications_seconds": [],
                    "handoff_seconds": None,
                }
                searches.append(entry)
                active[frame.conn_index] = entry
            elif frame.conn_index in active:
                entry = active[frame.conn_index]
                if entry["handoff_seconds"] is not None:
                    continue
                elapsed = round(frame.frame_ts - entry["started_at"], 3)
                if subtype.value == 1:
                    entry["search_polls_seconds"].append(elapsed)
                elif subtype.value == 2:
                    entry["peer_publications_seconds"].append(elapsed)
        elif frame.id == 0x10 and frame.conn_index in active:
            entry = active[frame.conn_index]
            if entry["handoff_seconds"] is None:
                entry["handoff_seconds"] = round(frame.frame_ts - entry["started_at"], 3)
    return searches


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("captures", type=Path, nargs="+")
    args = parser.parse_args()
    print(json.dumps([row for path in args.captures for row in summarize(path)], indent=2))


if __name__ == "__main__":
    main()
