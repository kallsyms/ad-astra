#!/usr/bin/env python3
"""Export source-qualified Warsat sites from verified installed encounter graphs.

This selects placed controllers and native squad categories, not a recovered
Bungie server script. Scheduling, download rate and bounded population policy
remain explicit runtime policy. Run verify_package_tag_blocks.py before tag
extraction and package_encounter_graph.py before this exporter.
"""
import argparse
import json
from pathlib import Path
import re

from json_artifact import write_json


def export(graph, catalog, planet):
    definitions = graph['definitions']
    controllers = graph['controllers']
    sites = []
    sources = {}
    for objective in controllers:
        if objective['variant'] != 32 or not objective['name'].startswith('pf_event_countdown_'):
            continue
        prefix = objective['name'].split('.pf_preset.')[0]
        scope = objective['scopes']
        if len(scope) != 1 or scope[0]['state_index'] != 0:
            raise ValueError('Warsat objective must have one qualified ambient scope')
        related = [c for c in controllers if c['key'] == objective['key']
                   and c['name'].startswith(prefix + '.') and c['scopes'] == scope]
        def one(name, family):
            matches = [c for c in related if c['name'] == prefix + '.' + name and c['variant'] == family]
            if len(matches) != 1:
                raise ValueError(f'{prefix}: expected one {family}/{name}')
            return matches[0]
        def binding(c):
            source = definitions[c['config_tag']]
            sources[c['config_tag']] = source['sha256']
            return dict(registry=c['key'], family=c['variant'], index=c['index'], name=c['name'])
        spawner = one('o_event_countdown_object_spawner', 4)
        monitor = one('pm_event_countdown_sudden_death', 28)
        if monitor['source_resource'] != f"{spawner['key']}:4:{spawner['index']}":
            raise ValueError('Warsat monitor does not observe its placed spawner')
        if len(spawner['placements']) != 1:
            raise ValueError('Warsat spawner must have one source placement')
        placement = spawner['placements'][0]
        sources[placement['template']] = definitions[placement['template']]['sha256']
        ai = one('obj_event' if '2factions' in prefix else 'obj_event_enemy_enter', 3)
        if not ai['ai']['policies']:
            raise ValueError('Warsat AI objective lacks source routing policies')
        waves = []
        for c in related:
            match = re.search(r'\.sq_side_([ab])_wave\[([0-3])\]$', c['name'])
            single = re.search(r'\.sq_event_countdown_wave\[([0-7])\]$', c['name'])
            if c['variant'] != 1 or match is None and single is None:
                continue
            squad = definitions[c['squad_definition']]
            sources[c['squad_definition']] = squad['sha256']
            counts = [int(any(member['alternatives'])) for member in squad['members']]
            if not counts or not any(counts):
                raise ValueError('Warsat wave has no authored combatant category')
            waves.append(dict(controller=binding(c), tier=int(match[2] if match else single[1]), side=match[1] if match else '',
                              member_counts=counts, definition_tag=c['squad_definition']))
        if {w['tier'] for w in waves} != set(range(4 if '2factions' in prefix else 8)):
            raise ValueError('Warsat site lacks its four authored wave tiers')
        covers = [binding(c) for c in related if c['variant'] == 4 and '.o_warsat_cover[' in c['name']]
        sequences = {c['name'].rsplit('.', 1)[-1]: binding(c) for c in related
                     if c['variant'] == 5 and '.pf_preset.' in c['name']}
        sites.append(dict(catalog=catalog, planet=planet, map_bubble=scope[0]['map_bubble'],
                          state_hash=scope[0]['state_hash'], prefix=prefix,
                          objective=binding(objective), spawner=binding(spawner),
                          beacon=binding(one('o_event_countdown_beacon', 4)),
                          ghost=binding(one('o_event_countdown_ghost', 4)),
                          filter=binding(one('_object_filter', 33)), monitor=binding(monitor),
                          ai_objective=binding(ai), ai_policy_rows=[p['row'] for p in ai['ai']['policies']],
                          position=placement['position'], covers=covers, waves=waves,
                          sequences=sequences))
    return sites, sources


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--earth', required=True, type=Path)
    parser.add_argument('--moon', required=True, type=Path)
    parser.add_argument('--mars', required=True, type=Path)
    parser.add_argument('--output', required=True, type=Path)
    args = parser.parse_args()
    sites, sources = [], {}
    for planet, catalog, path in [('earth', 'patrol_world', args.earth),
                                  ('moon', 'moon_world', args.moon),
                                  ('mars', 'mars_world', args.mars)]:
        graph = json.loads(path.read_text())
        if graph['unresolved']:
            raise ValueError(f'{planet}: unresolved typed graph references')
        rows, hashes = export(graph, catalog, planet)
        sites.extend(rows)
        sources.update(hashes)
    write_json(args.output, dict(format_version=1, game='Destiny PS3 1.24',
        policy='Source placements and controller identities; runtime rates/populations are reconstructed.',
        sites=sites, source_hashes=sources), indent=2)
    print(f'{len(sites)} source-qualified Warsat sites')


if __name__ == '__main__':
    main()
