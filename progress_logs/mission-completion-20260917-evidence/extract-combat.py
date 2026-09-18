#!/usr/bin/env python3
"""Read-only June16 combat XP audit; emit scalar evidence without packet bodies."""
import argparse
import contextlib
import functools
import hashlib
import io
import json
from pathlib import Path
import re
import sys

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "tools"))
from analyze_collection_trial import incident
from analyze_mission_reconciliation import classify
from decode_bap_schema_bits import BitReader, ElfImageClient, decode_schema
from diff_bap_capture import load_frames


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--elf", required=True, type=Path)
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    source = Path("captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl")
    frames = load_frames(ROOT / source)
    client = ElfImageClient(args.elf, 0x10000)
    client.schema_root_for_handle = functools.lru_cache(None)(client.schema_root_for_handle)
    updates, kills = [], []
    seen = set()
    for frame in frames:
        ref = dict(connection=frame.conn_index, frame=frame.frame_order,
                   frame_index=frame.frame_index, time=frame.frame_ts)
        if frame.id == 8 and frame.payload[9:13] == bytes.fromhex("00000012"):
            decoded = incident(frame.payload[21:])
            if classify(decoded["events"]) in ("kill", "precision_kill"):
                identity = (frame.conn_index, hashlib.sha256(frame.payload[21:]).digest())
                if identity not in seen:
                    kills.append(dict(**ref, tags=decoded["events"]))
                    seen.add(identity)
        if frame.conn_index != 0:
            continue
        for parent in frame.parents:
            for child in parent.children:
                if child.token != 0x0eb6ac38 or child.key != 0x60000019d42416a9:
                    continue
                output, reader = io.StringIO(), BitReader(child.payload)
                with contextlib.redirect_stdout(output):
                    decode_schema(client, reader, 0x80801732, depth=0, max_depth=15,
                                  path="root", seen=set(), decode_arrays=True,
                                  array_show_empty=False, array_entry_limit=0)
                values = [int(x) for x in re.findall(
                    r"root\.4\.0\.[012]: .*?decoded=(-?\d+)", output.getvalue())]
                if len(values) == 3:
                    assert reader.remaining() <= 7
                    assert reader.read_uint(reader.remaining()) == 0
                    updates.append(dict(**ref, values=values))
    missions = {}
    for name, connections, first, last, mapping in [
        ("restoration", {2, 3}, 3163, 5310,
         {2547: 20, 2633: 35, 658: 20, 1411: 250}),
        ("warmind", {13, 15, 16}, 56828, 60609,
         {2547: 20, 2633: 35, 1899: 55, 658: 20, 3055: 35, 605: 30}),
    ]:
        selected = [k for k in kills if k["connection"] in connections and first <= k["frame"] <= last]
        start = selected[0]["time"]
        baseline = [u for u in updates if u["time"] < start][-1]
        receipts = [u for u in updates if u["time"] >= start][:len(selected)]
        assert len(receipts) == len(selected)
        previous, pairs, total, counts = baseline, [], 0, {}
        for kill, receipt in zip(selected, receipts):
            tags = [tag for tag in mapping if tag in kill["tags"]]
            assert len(tags) == 1
            tag, delta = tags[0], receipt["values"][1] - previous["values"][1]
            assert 0 <= receipt["time"] - kill["time"] < 1
            assert delta == mapping[tag]
            assert receipt["values"][2] - previous["values"][2] == delta
            assert receipt["values"][0] - previous["values"][0] == delta
            pairs.append(dict(kill=kill, update=receipt, delta=delta))
            total += delta
            counts[tag] = counts.get(tag, 0) + 1
            previous = receipt
        assert total == receipts[-1]["values"][1] - baseline["values"][1]
        missions[name] = dict(baseline=baseline, kills=len(selected), combat_xp=total,
                              tag_xp=mapping, tag_counts=counts, pairs=pairs)
    result = dict(source=str(source), source_sha256=hashlib.sha256((ROOT / source).read_bytes()).hexdigest(),
                  scope="Ordered owned solo kills matched to complete subclass root.4.0 XP updates; all three counters agree. No victim names, difficulty formula, or global tag policy inferred.",
                  schema="80801732 -> root.4 80801846 -> root.4.0 8080176b",
                  missions=missions)
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({name: {k: m[k] for k in ("kills", "combat_xp", "tag_xp", "tag_counts")}
                      for name, m in missions.items()}, indent=2))


if __name__ == "__main__":
    main()
