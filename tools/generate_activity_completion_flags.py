#!/usr/bin/env python3
"""Join exported activity completion hashes to active PS3 activity/source tables."""
import argparse
import hashlib
import struct
from pathlib import Path
from generate_director_unlock_slot_catalog import load_manifest, load_source_flags, parse_node_requirements
from json_artifact import write_json


def generate(manifest, activities, flags):
    connection, _, _, definitions, _ = load_manifest(manifest)
    connection.close()
    _, by_hash, _ = load_source_flags(flags)
    # Validate the exact active row even though this join needs all nodes,
    # including those without simple requirements.
    _, activity_sha = parse_node_requirements(activities)
    data = activities.read_bytes()
    count = struct.unpack_from('>I', data, 4)[0]
    native = {struct.unpack_from('>I', data, 0x70 + i * 8)[0] for i in range(count)}
    mappings = []
    for activity in sorted(native):
        d = definitions.get(activity, {})
        flag_hash = d.get('completionFlagHash', 0)
        if flag_hash in by_hash:
            mappings.append(dict(activityHash=activity, completionFlagHash=flag_hash))
    return dict(activityTableSHA256=activity_sha,
                sourceFlagsSHA256=hashlib.sha256(flags.read_bytes()).hexdigest(),
                manifestSHA256=hashlib.sha256(manifest.read_bytes()).hexdigest(),
                mappings=mappings)


if __name__ == '__main__':
    p = argparse.ArgumentParser(description=__doc__)
    for arg in ('manifest', 'activities', 'flags'):
        p.add_argument(arg, type=Path)
    p.add_argument('--output', required=True, type=Path)
    args = p.parse_args()
    write_json(args.output, generate(args.manifest, args.activities, args.flags), indent=2)
