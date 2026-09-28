#!/usr/bin/env python3
"""Export authored public-world squad candidates, never captured population.

Use only tags extracted from prepare_manifest_package_view.py's registered view.
Missing squad definitions are reported as tag requests; verify their blocks before
extracting them. Candidate arrays are alternatives, not desired member counts.
"""
import argparse
import hashlib
import json
from pathlib import Path

import package_sensor_catalog as package


def squad_members(blob):
    if package.word(blob, 0) != len(blob):
        raise ValueError('squad definition size mismatch')
    members = []
    for offset in package.array(blob, 0x1c, 0x808014d6, 28):
        alternatives = []
        for field in (offset + 4, offset + 12, offset + 20):
            entities = []
            for entry in package.array(blob, field, 0x80801348, 12):
                relative = package.word(blob, entry)
                if relative & 0x80000000:
                    relative -= 1 << 32
                payload = entry + relative
                if package.word(blob, payload - 4) != 0x80800406:
                    raise ValueError('unsupported squad candidate payload')
                entities.append(f'{package.word(blob, payload):08x}')
            alternatives.append(entities)
        members.append(dict(name_hash=f'{package.word(blob, offset):08x}',
                            alternatives=alternatives))
    if len(members) > 8:
        raise ValueError('squad member categories exceed authority vector')
    return members


def export(tags, scenario):
    authored = package.parse_scenario(tags[scenario][1])
    scene_rows = []
    objects = set()
    for state in authored['states']:
        scene = package.scene_objects(tags, int(state['entry_tag'], 16))
        scene_rows.append((state, scene))
        objects.update(int(tag, 16) for tag in scene['objects'])
    catalog = package.build_catalog(tags, objects)
    definitions, missing = {}, set()
    for obj in catalog['objects']:
        for placement in obj['placements']:
            for binding in placement['bindings']:
                if binding['variant'] != 1 or binding['component_class'] != '808007bc':
                    continue
                config = tags[int(binding['config_tag'], 16)][1]
                definition = package.word(config, binding['descriptor_offset'] + 0x44)
                key = (obj['tag'], binding['key'], binding['index'])
                if definition not in tags:
                    missing.add(f'{definition:08x}')
                    continue
                cls, blob, _ = tags[definition]
                if cls != 0x808012d9:
                    raise ValueError('unsupported squad definition class')
                row = dict(definition_tag=f'{definition:08x}',
                           definition_sha256=hashlib.sha256(blob).hexdigest(),
                           members=squad_members(blob))
                if key in definitions and definitions[key] != row:
                    raise ValueError('conflicting squad bindings')
                definitions[key] = row
    scenes = []
    for state, scene in scene_rows:
        sensors = package.scene_roster(catalog, scene['objects'], scene['map_bubble'], scene['object_groups'])
        squads = []
        for sensor in sensors:
            if sensor['variant'] != 1 or 1 not in sensor['resource_groups']:
                continue
            matches = [definitions[(obj, sensor['key'], sensor['index'])]
                       for obj in scene['objects'] if (obj, sensor['key'], sensor['index']) in definitions]
            if not matches:
                continue
            if any(row != matches[0] for row in matches):
                raise ValueError('ambiguous scene squad definition')
            squads.append(dict(key=sensor['key'], index=sensor['index'], name=sensor['name'], **matches[0]))
        scenes.append(dict(map_bubble=scene['map_bubble'], state_index=state['state_index'],
                           state_hash=state['state_hash'], squads=squads))
    return dict(format_version=1, scenario_tag=f'{scenario:08x}', scenes=scenes), sorted(missing)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--tags', type=Path, action='append', required=True)
    parser.add_argument('--scenario', required=True, type=lambda x: int(x, 16))
    parser.add_argument('--output', type=Path, required=True)
    parser.add_argument('--missing', type=Path, required=True)
    args = parser.parse_args()
    tags = {}
    for directory in args.tags:
        for tag, value in package.load_tags(directory).items():
            if tag in tags and tags[tag][:2] != value[:2]:
                raise ValueError(f'conflicting source {tag:08x}')
            tags[tag] = value
    result, missing = export(tags, args.scenario)
    args.missing.write_text(json.dumps(missing, indent=2) + '\n')
    if missing:
        print(f'{len(missing)} squad definitions require verified extraction')
        return 1
    args.output.write_text(json.dumps(result, indent=2) + '\n')
    return 0


if __name__ == '__main__':
    raise SystemExit(main())
