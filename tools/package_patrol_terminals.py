#!/usr/bin/env python3
"""Export authored Patrol terminal locations and interaction identities.

Consumes package_sensor_catalog.py's full offline catalog and registered tags.
Positions describe objects, not safe player relocation destinations.
"""
import argparse
import json
from pathlib import Path

import package_sensor_catalog as package
from package_collectibles import placements


def export(catalog, tags):
    terminals = []
    for obj in catalog['objects']:
        slots = {(s['variant'], s['index']): s['name'] for s in obj['slots']}
        for placement in obj['placements']:
            for binding in placement['bindings']:
                name = slots[binding['variant'], binding['index']]
                if binding['variant'] != 4 or not name.startswith('patrol_terminal'):
                    continue
                if binding['component_class'] != '8080092e':
                    raise ValueError('unsupported Patrol terminal controller')
                _, blob, _ = tags[int(binding['config_tag'], 16)]
                root = binding['descriptor_offset']
                candidates = placements(blob, root + 0x44)
                if len(candidates) != 1 or placement['map_bubble'] < 0:
                    raise ValueError('terminal requires one scoped placement')
                terminals.append(dict(key=obj['key'], index=binding['index'], name=name,
                                      map_bubble=placement['map_bubble'],
                                      token=f'{package.word(blob, root + 0x34):08x}',
                                      position=candidates[0]['position'],
                                      config_tag=binding['config_tag']))
    return dict(format_version=1, terminals=terminals)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--catalog', required=True, type=Path)
    parser.add_argument('--tags', required=True, type=Path)
    parser.add_argument('--output', required=True, type=Path)
    args = parser.parse_args()
    result = export(json.loads(args.catalog.read_text()), package.load_tags(args.tags))
    args.output.write_text(json.dumps(result, indent=2) + '\n')
    print(f"Exported {len(result['terminals'])} terminals")


if __name__ == '__main__':
    main()
