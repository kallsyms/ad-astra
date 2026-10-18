"""Compare independent package rosters with the one-off Go generator probe.

Usage: python3 compare_populations.py --input .d1/strike-population-audit-20261016
Run from the repository root. Writes compact evidence beside this script.
"""
import argparse
from collections import Counter
import csv
import hashlib
import json
from pathlib import Path
import subprocess

STRIKES = ('nexus', 'summoning-pits', 'cerberus-vae-iii', 'sunless-cell')
WORLDS = dict(zip(STRIKES, ('venus_world', 'moon_world', 'mars_world', 'dreadnaught_world')))
START_MAPS = dict(zip(STRIKES, (15, 2, 14, 19)))


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def identity(row):
    return row['key'], row['variant'], row['index']


def review_status(strike, name, method):
    if method != 'none':
        return 'implemented_activation'
    if strike == 'sunless-cell' and name.startswith('sq_blademaster'):
        return 'implemented_separate_sword_quest'
    if strike == 'summoning-pits' and name in ('sq_anti_camp', 'sq_anti_camp_2', 'sq_anti_camp_upper'):
        return 'missing_feature_corroborated_by_guide'
    if strike == 'nexus' and name.startswith('sq_floor2_fallen'):
        return 'likely_missing_traversal_population'
    if '_taken' in name or 'blight' in name:
        return 'unresolved_alternative_or_taken_encounter'
    if 'warpstorm' in name or 'dropship' in name or name.endswith('_ship'):
        return 'unresolved_transport_or_helper_controller'
    if 'interceptor' in name:
        return 'unresolved_vehicle_population'
    if strike == 'nexus' and name.endswith(('_6', '_8')):
        return 'unresolved_wave_size_alternative'
    if 'bounty' in name:
        return 'unresolved_quest_named_population'
    return 'unaccounted_activation_conditions'


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--input', required=True, type=Path)
    args = parser.parse_args()
    out = Path(__file__).parent
    raw = json.loads((args.input / 'rosters.json').read_text())
    runtime = json.loads((args.input / 'runtime.json').read_text())
    records, summaries, source_evidence = [], [], {}
    for strike in STRIKES:
        authored = raw[strike]
        catalog_path = Path(f'v2/internal/bap/content/{strike}_sensor_catalog.json')
        catalog = json.loads(catalog_path.read_text())
        assert authored['scenario_tag'] == catalog['scenario']['tag']
        recorded_scenario_hash = catalog.get('provenance', {}).get('scenario_sha256')
        if recorded_scenario_hash:
            assert authored['scenario_sha256'] == recorded_scenario_hash
        source_scenes = {s['state_hash']: s for s in authored['scenes']}
        for scene in catalog['scenario']['scenes']:
            source = source_scenes[scene['state_hash']]
            assert all(scene[k] == source[k] for k in ('map_bubble', 'state_index', 'entry_tag'))
        assert not authored['missing_candidate_definitions']
        retained = {(s['map_bubble'], s['state_index'], *identity(r))
                    for s in catalog['scenario']['scenes'] for r in s['sensors']}
        positive = {}
        for r in runtime['positive_commands']:
            if r['catalog'] == strike:
                positive.setdefault((r['registry'], r['family'], r['index']), []).append(r['effect'])
        fixed_squads = {}
        for binding in authored['fixed_actor_bindings']:
            actor = binding['key'], 2, binding['index']
            if actor not in positive:
                continue
            packed = int(binding['squad_packed'], 16)
            assert packed >> 24 == 1
            squad = binding['squad_key'], 1, packed & 0xffff
            fixed_squads.setdefault(squad, set()).update(positive[actor])
        definitions = {(s['map_bubble'], s['state_index'], r['key'], r['index']): r
                       for s in authored['candidates']['scenes'] for r in s['squads']}
        scenario_records = []
        evidence_scenes = []
        for scene in authored['scenes']:
            sensors = [r for r in scene['sensors'] if r['variant'] == 1
                       and {0, 2}.intersection(r['resource_groups'])]
            if not sensors:
                continue
            evidence_scenes.append({k: scene[k] for k in ('map_bubble', 'state_index', 'state_hash', 'entry_tag', 'object_groups')})
            for r in sensors:
                key = identity(r)
                method = 'squad_demand' if key in positive else 'fixed_actor' if key in fixed_squads else 'none'
                definition = definitions.get((scene['map_bubble'], scene['state_index'], r['key'], r['index']))
                # Fixed-only native controllers need not have a dynamic candidate definition.
                row = {
                    'strike': strike, 'map': scene['map_bubble'], 'state': scene['state_index'],
                    'registry': r['key'], 'index': r['index'], 'name': r['name'],
                    'resource_groups': r['resource_groups'],
                    'retained_in_runtime_catalog': (scene['map_bubble'], scene['state_index'], *key) in retained,
                    'activation': method,
                    'effects': sorted(set(positive.get(key, [])) | fixed_squads.get(key, set())),
                    'review': review_status(strike, r['name'], method),
                    'definition_tag': definition['definition_tag'] if definition else None,
                    'definition_sha256': definition['definition_sha256'] if definition else None,
                    'candidate_tier_lengths': [[len(t) for t in m['alternatives']] for m in definition['members']] if definition else None,
                }
                scenario_records.append(row)
        records.extend(scenario_records)
        counts = Counter(r['activation'] for r in scenario_records)
        by_map = []
        for map_id in sorted({r['map'] for r in scenario_records}):
            rs = [r for r in scenario_records if r['map'] == map_id]
            by_map.append({'map': map_id, 'authored': len(rs), 'activated': sum(r['activation'] != 'none' for r in rs)})
        summaries.append({'strike': strike, 'scenario_tag': authored['scenario_tag'],
                          'authored_private_squad_controllers': len(scenario_records),
                          'activated': len(scenario_records) - counts['none'],
                          'dynamic_squad_demand': counts['squad_demand'], 'fixed_actor_squads': counts['fixed_actor'],
                          'unactivated_in_ordinary_builders': counts['none'],
                          'usage_percent_not_retail_completeness': round(100 * (len(scenario_records)-counts['none'])/len(scenario_records), 1),
                          'by_map': by_map, 'review_categories': dict(Counter(r['review'] for r in scenario_records)),
                          'missing_from_runtime_catalog': sum(not r['retained_in_runtime_catalog'] for r in scenario_records)})
        used_objects = {tag for s in evidence_scenes for group in s['object_groups'] for tag in group}
        source_evidence[strike] = {'scenario_sha256': authored['scenario_sha256'], 'runtime_has_scenario_hash':bool(recorded_scenario_hash), 'scenes': evidence_scenes,
                                   'object_sha256': {tag: authored['source_hashes'][tag] for tag in sorted(used_objects)},
                                   'runtime_catalog_sha256': digest(catalog_path)}

    ambient_summary, ambient_starts = [], []
    for strike, world in WORLDS.items():
        rows = [r for r in runtime['ambient'] if r['catalog'] == world]
        ambient_summary.append({'catalog': world, 'registered': world in runtime['ambient_catalogs'],
                                'runtime_catalog_scene_squads': len(rows),
                                'name_filter_eligible': sum(r['eligible'] for r in rows),
                                'positive_demand_seed_1_budget_16': sum(any(r.get('default_seed_counts', [])) for r in rows),
                                'missing_definitions_in_independent_world_extract': len(raw[world]['missing_candidate_definitions'])})
        start = START_MAPS[strike]
        source = [r for s in raw[world]['scenes'] if s['map_bubble'] == start and s['state_index'] == 0
                  for r in s['sensors'] if r['variant'] == 1 and 1 in r['resource_groups']]
        sample = [r for r in rows if r['map'] == start and r['state'] == 0]
        ambient_starts.append({'strike':strike, 'world':world, 'map':start,
                               'authored_group1_squads_in_start_area':len(source),
                               'eligible':sum(r['eligible'] for r in sample),
                               'generated_actor_demand_seed_1_budget_16':sum(sum(r.get('default_seed_counts',[])) for r in sample),
                               'authored_names':[r['name'] for r in source]})

    for name, data in [('private-groups.json', records), ('source-evidence.json',source_evidence),
                       ('ambient-generator-probe.json',runtime['ambient']),
                       ('positive-commands.json',runtime['positive_commands'])]:
        (out/name).write_text(json.dumps(data,indent=2)+'\n')
    with (out/'private-groups.csv').open('w',newline='') as handle:
        fields=['strike','map','state','registry','index','name','retained_in_runtime_catalog','activation','effects','review','definition_tag']
        writer=csv.DictWriter(handle,fieldnames=fields,extrasaction='ignore');writer.writeheader()
        for row in records:writer.writerow({**row,'effects':'; '.join(row['effects'])})
    summary={
        'date':'2026-10-16', 'revision':subprocess.check_output(['git','rev-parse','HEAD'],text=True).strip(),
        'method':'Independent raw scenario/resource/placement parsing; execute production population and initialization builders offline; join positive dynamic demand or enabled fixed actors to authored squads. Shared ambient constructors executed with seed 1 and budget 16.',
        'scope':'Ordinary Director strikes. Family 1 controllers in authored resource groups 0/2, counted once per scene/key/index. Shared group 1 populations reported separately.',
        'limitations':[
            'Activation-capability counts, not real-client allocation, natural event reachability, correct timing, quantities, or retail completeness.',
            'The private denominator includes mutually exclusive variants, transports and helper controllers. An unactivated controller is not automatically a missing enemy.',
            'All four private inventories have complete candidate-definition extraction. Independent world inventories lack 5 Venus and 72 Mars candidate definitions, but scene sensor rosters are complete; ambient output is separately measured from actual runtime catalogs.',
            'No RPCS3 gameplay or production changes. Generated effect lists were reviewed against mission scripts, but exhaustive event-path exploration is outside this audit.',
            'Other mission/event-specific writers can populate parts of a shared world; zero shared ambient output is not a claim that a destination can never contain any enemies.',
        ],
        'strikes':summaries, 'shared_ambient':ambient_summary, 'starting_areas':ambient_starts,
        'source_files_sha256': {str(p):digest(p) for p in sorted(Path('v2/internal/bap').glob('*.go'))
                                if any(part in p.name for part in ('nexus','summoning_pits','cerberus_vae_iii','sunless_cell','public_world_state','mission_population','mission_encounter')) and not p.name.endswith('_test.go')},
    }
    (out/'summary.json').write_text(json.dumps(summary,indent=2)+'\n')
    print(json.dumps(summaries,indent=2))


if __name__ == '__main__':
    main()
