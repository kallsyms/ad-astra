#!/usr/bin/env python3
"""Retain normal Iron Temple registrations and three authored torch dependencies.

This source export does not authorize a new native interaction target or a safe
player landing. Component interface bindings are preserved with their actual
64-bit layout rather than interpreting their operands as event IDs.
"""

import argparse
import gzip
import hashlib
import json
from pathlib import Path
import struct

from activity_index import array
from roi_strike_contract import placement


def export(source_path, tags):
    source = json.loads(gzip.decompress(source_path.read_bytes()))
    hashes = {}

    def read(tag):
        paths = list(tags.glob(f"{tag:08x}_*.bin"))
        if len(paths) != 1:
            raise ValueError(f"extract exactly one {tag:08x}")
        data = paths[0].read_bytes()
        if struct.unpack_from("<Q", data)[0] != len(data):
            raise ValueError("resource extent mismatch")
        hashes[f"{tag:08x}"] = hashlib.sha256(data).hexdigest()
        return data

    def bindings(template):
        blob = read(template)
        components = [struct.unpack_from("<I", blob, row)[0]
                      for row in array(blob, 32, 0x80800715, 12)]

        def endpoint(at):
            scope, resource, view, schema, component = struct.unpack_from("<5Q", blob, at)
            if scope != 0x811C9DC5:
                raise ValueError("unexpected component binding scope")
            if resource != 0xFFFFFFFF:
                if component >= len(components) or components[component] != resource:
                    raise ValueError("binding does not name its declared component")
            elif component != 0xFFFF or schema != 0xFFFFFFFF:
                raise ValueError("malformed absent component interface")
            return dict(resource=f"{resource:08x}", view=view,
                        schema=f"{schema:08x}", component=component)

        rows = []
        for at in array(blob, 48, 0x8080054E, 88):
            channel, reserved = struct.unpack_from("<iI", blob, at + 80)
            if reserved:
                raise ValueError("reserved binding word is nonzero")
            rows.append(dict(input=endpoint(at), output=endpoint(at + 40), channel=channel))
        return dict(components=[f"{tag:08x}" for tag in components], bindings=rows)

    torches = []
    for slot in (9, 10, 11):
        candidates = [row for row in source["descriptors"]
                      if row["key"] == "2d745a7a" and row["variant"] == 4 and row["index"] == slot]
        if len(candidates) != 1:
            raise ValueError("torch controller is missing or ambiguous")
        descriptor = candidates[0]
        config = read(int(descriptor["config_tag"], 16))
        placed = list(array(config, descriptor["descriptor_offset"] + 104, 0x80800406, 144))
        if len(placed) != 1:
            raise ValueError("torch does not have one authored placed entity")
        entity = placement(config, placed[0])
        torches.append(dict(slot=slot, descriptor=descriptor, placement_local=entity,
                            entity=bindings(int(entity["template"], 16))))
    scenario = read(0x8180A010)
    return dict(format_version=1,
                activity=dict(index=398, hash=2319702946, activity_type=1589650888,
                              destination=2468353467, scenario_symbol="social_observatory"),
                excluded_node=dict(index=383, hash=4203094490, scenario_symbol="cinematic_efrideet"),
                scenario=dict(tag="8180a010", name=source["scenario"]["name"],
                              primary_checksum=f"{struct.unpack_from('<I', scenario, 12)[0]:08x}",
                              world_checksum=f"{struct.unpack_from('<I', scenario, 16)[0]:08x}",
                              scenes=[{k: row[k] for k in ("map_bubble", "state_index", "state_hash", "entry_tag")}
                                      for row in source["scenario"]["scenes"]]),
                common=dict(registry="40aebf90", scoreboard=0, timer=1, lifetime=2,
                            experience=3, first_player=4, player_count=30),
                controller=dict(registry="2d745a7a", map_bubble=1, state_index=0,
                                object_sense="80800387", object_authority="808007d9",
                                firepit_player_filter=70),
                torches=torches,
                unresolved=["native interaction target/use-point binding",
                            "complete placed-group transform before world-distance guards",
                            "normal social admission and NPC activation bridge",
                            "exactly-once persisted lit state after qualified native use"],
                source_hashes=hashes)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("source", type=Path)
    parser.add_argument("tags", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    args.output.write_text(json.dumps(export(args.source, args.tags), indent=2) + "\n")
    print("Exported normal social registration and three distinct torch dependency graphs")


if __name__ == "__main__":
    main()
