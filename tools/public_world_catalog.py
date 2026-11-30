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

from json_artifact import write_json
import package_sensor_catalog as package
import package_placement


def ai_objective_metadata(config, binding):
    # The encounter exporter imports squad_members from this module. Load its
    # shared native AI decoder after both modules have finished initialization.
    from package_encounter_graph import parse_ai_policies

    return dict(key=binding['key'], index=binding['index'],
                config_tag=binding['config_tag'],
                config_sha256=hashlib.sha256(config).hexdigest(),
                **parse_ai_policies(config, binding['descriptor_offset']))


def squad_members(blob):
    if package.word(blob, 0) != len(blob):
        raise ValueError('squad definition size mismatch')
    members = []
    for member in package_placement.squad_candidates(blob):
        alternatives = [[candidate['placement']['template'] for candidate in tier]
                        for tier in member['tiers']]
        members.append(dict(name_hash=member['name_hash'], alternatives=alternatives))
    if len(members) > 8:
        raise ValueError('squad member categories exceed authority vector')
    return members


def export(tags, scenario, resource_groups=(1,), catalog_builder=None):
    authored = package.parse_scenario(tags[scenario][1])
    scene_rows = []
    objects = set()
    for state in authored['states']:
        scene = package.scene_objects(tags, int(state['entry_tag'], 16))
        scene_rows.append((state, scene))
        objects.update(int(tag, 16) for tag in scene['objects'])
    catalog = (catalog_builder or package.build_catalog)(tags, objects)
    definitions, objectives, missing = {}, {}, set()
    for obj in catalog['objects']:
        for placement in obj['placements']:
            for binding in placement['bindings']:
                if binding['variant'] == 3 and binding['component_class'] == '80800560':
                    config = tags[int(binding['config_tag'], 16)][1]
                    key = (obj['tag'], binding['key'], binding['index'])
                    row = ai_objective_metadata(config, binding)
                    if key in objectives and objectives[key] != row:
                        raise ValueError('conflicting AI objective bindings')
                    objectives[key] = row
                    continue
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
            if sensor['variant'] != 1 or not set(resource_groups).intersection(sensor['resource_groups']):
                continue
            matches = [definitions[(obj, sensor['key'], sensor['index'])]
                       for obj in scene['objects'] if (obj, sensor['key'], sensor['index']) in definitions]
            if not matches:
                continue
            if any(row != matches[0] for row in matches):
                raise ValueError('ambiguous scene squad definition')
            row = dict(key=sensor['key'], index=sensor['index'], name=sensor['name'], **matches[0])
            if '._squad[' in sensor['name']:
                objective_name = sensor['name'].split('._squad[', 1)[0] + '._objective'
                siblings = [candidate for candidate in sensors
                            if candidate['key'] == sensor['key']
                            and candidate['variant'] == 3
                            and candidate['name'] == objective_name]
                if len(siblings) > 1:
                    raise ValueError('ambiguous named AI objective')
                if siblings:
                    sibling = siblings[0]
                    routes = [objectives[(obj, sibling['key'], sibling['index'])]
                              for obj in scene['objects']
                              if (obj, sibling['key'], sibling['index']) in objectives]
                    if not routes or any(route != routes[0] for route in routes):
                        raise ValueError('missing or ambiguous AI objective definition')
                    row['ai_objective'] = dict(name=objective_name, **routes[0])
            squads.append(row)
        scenes.append(dict(map_bubble=scene['map_bubble'], state_index=state['state_index'],
                           state_hash=state['state_hash'], squads=squads))
    return dict(format_version=1, scenario_tag=f'{scenario:08x}', scenes=scenes), sorted(missing)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--tags', type=Path, action='append', required=True)
    parser.add_argument('--scenario', required=True, type=lambda x: int(x, 16))
    parser.add_argument('--output', type=Path, required=True)
    parser.add_argument('--missing', type=Path, required=True)
    parser.add_argument('--resource-group', type=int, choices=(0, 1, 2), action='append',
                        help='Authored resource groups to export; default: ambient group1.')
    args = parser.parse_args()
    tags = {}
    for directory in args.tags:
        for tag, value in package.load_tags(directory).items():
            if tag in tags and tags[tag][:2] != value[:2]:
                raise ValueError(f'conflicting source {tag:08x}')
            tags[tag] = value
    result, missing = export(tags, args.scenario, args.resource_group or (1,))
    args.missing.write_text(json.dumps(missing, indent=2) + '\n')
    if missing:
        print(f'{len(missing)} squad definitions require verified extraction')
        return 1
    write_json(args.output, result, indent=2)
    return 0


if __name__ == '__main__':
    raise SystemExit(main())
