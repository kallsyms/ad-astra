"""Reparse complete scenario rosters from tag extracts, without runtime filters.

Usage: python3 extract_rosters.py --tools tools --tags DIR [--tags DIR ...]
Outputs JSON to stdout. No emulator or server is started.
"""
import argparse
import hashlib
import json
from pathlib import Path
import sys

SCENARIOS = {
    'nexus': 0x80fe00bf,
    'summoning-pits': 0x80d4c07f,
    'cerberus-vae-iii': 0x80d000f1,
    'sunless-cell': 0x81270086,
    'venus_world': 0x80ff42f4,
    'moon_world': 0x80d5e13d,
    'mars_world': 0x80d12225,
    'dreadnaught_world': 0x8127e282,
}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--tools', type=Path, required=True)
    parser.add_argument('--tags', type=Path, action='append', required=True)
    args = parser.parse_args()
    sys.path.insert(0, str(args.tools))
    import package_sensor_catalog as package
    import public_world_catalog as world

    tags = {}
    conflicts = set()
    for directory in args.tags:
        incoming = package.load_tags(directory)
        for tag, entry in incoming.items():
            if tag in tags and tags[tag][:2] != entry[:2]:
                conflicts.add(f'{tag:08x}')
            else:
                tags[tag] = entry
    output = {}
    for name, tag in SCENARIOS.items():
        authored = package.parse_scenario(tags[tag][1])
        scenes = []
        selected = set()
        for state in authored['states']:
            scene = {**state, **package.scene_objects(tags, int(state['entry_tag'], 16))}
            scenes.append(scene)
            selected.update(int(value, 16) for value in scene['objects'])
        catalog = package.build_catalog(tags, selected)
        if catalog['missing_tags']:
            raise ValueError(f'{name}: missing {catalog["missing_tags"]}')
        relevant_conflicts = conflicts.intersection(catalog['sources'])
        if relevant_conflicts:
            raise ValueError(f'{name}: conflicting used tags {sorted(relevant_conflicts)}')
        for scene in scenes:
            roster = package.scene_roster(catalog, scene['objects'], scene['map_bubble'], scene['object_groups'])
            scene['sensors'] = [row for row in roster if row['variant'] in (1, 2)]
        candidates, missing = world.export(tags, tag, resource_groups=(0, 1, 2))
        fixed = []
        for obj in catalog['objects']:
            for placement in obj['placements']:
                for binding in placement['bindings']:
                    if binding['variant'] != 2:
                        continue
                    config_tag = int(binding['config_tag'], 16)
                    blob = tags[config_tag][1]
                    offset = binding['descriptor_offset']
                    fixed.append({
                        'object': obj['tag'], 'map_bubble': placement['map_bubble'],
                        **binding,
                        'squad_key': f'{package.word(blob, offset + 68):08x}',
                        'squad_packed': f'{package.word(blob, offset + 72):08x}',
                        'config_sha256': hashlib.sha256(blob).hexdigest(),
                    })
        output[name] = {
            'scenario_tag': f'{tag:08x}', 'scenario_name': authored['name'],
            'scenario_sha256': hashlib.sha256(tags[tag][1]).hexdigest(),
            'scenes': scenes, 'candidates': candidates,
            'missing_candidate_definitions': missing, 'fixed_actor_bindings': fixed,
            'source_hashes': {key: value['sha256'] for key, value in catalog['sources'].items()},
        }
        print(f'{name}: {len(scenes)} scenes, {len(selected)} object tables, '
              f'{len(missing)} missing candidate definitions', file=sys.stderr)
    json.dump(output, sys.stdout, indent=2)
    print()


if __name__ == '__main__':
    main()
