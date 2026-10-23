#!/usr/bin/env python3
"""Join complete source census, definition inventory and independent retail demands.

This report builder does not simulate mission execution or establish activation
from a source reference. Actual serving checks are archived separately.
"""
from pathlib import Path
from collections import Counter
import gzip
import hashlib
import json

ROOT = Path(__file__).resolve().parents[3]
OUT = Path(__file__).resolve().parent


def read(name):
    path = OUT / name
    raw = path.read_bytes()
    return json.loads(gzip.decompress(raw) if path.suffix == '.gz' else raw)


def write(name, value):
    raw = (json.dumps(value, indent=2) + '\n').encode()
    (OUT / name).write_bytes(gzip.compress(raw, mtime=0))


source = read('squad-source-closure.json.gz')
catalog = read('source-controller-inventory.json')['controllers']
commands = read('command-inventory.json.gz')
observations = read('retail-squad-fields.json')
definitions = {row['tag']: row for row in source['definitions']}
bindings = {
    f"{row['key']}:1:{row['index']}": row for row in source['controllers']
    if row['variant'] == 1 and row.get('squad_definition')
}
groups = []
for key, controller in catalog.items():
    if controller['variant'] != 1:
        continue
    binding = bindings[key]
    definition = definitions[binding['squad_definition']]
    direct = [row for row in commands if row['key'] == key
              and any(value > 0 for value in (row['state'].get('DesiredMemberCounts') or []))]
    actors = [row for row in commands if row['family'] == 2
              and row['name'].startswith(controller['name'] + '__') and row['state'].get('Enabled')]
    retail = [row for row in observations
              if f"{row['sensor']['key']:08x}:{row['sensor']['variant']}:{row['sensor']['index']}" == key
              and any(value > 0 for value in row['desired_member_counts'])]
    if direct:
        status = 'implemented_member_demand_definition'
    elif actors:
        status = 'fixed_actor_definition_present_no_positive_retail_F1_witness'
    elif retail:
        status = 'missing_observed_retail_member_demand'
    else:
        status = 'unresolved_catalog_candidate_no_positive_retail_demand_witness'
    row = dict(
        controller_key=key, name=controller['name'], source_scopes=binding['scopes'],
        source_config=binding['config_tag'], squad_definition=definition['tag'],
        squad_sha256=definition['sha256'], members=definition.get('members', []),
        placement_sources=definition.get('placement_sources', {}), classification=status,
        command_sites=[{name: command[name] for name in ['site', 'state', 'restart']} for command in direct],
        fixed_actor_sites=sorted({command['site'] for command in actors}),
        retail_positive_observations=[{name: obs[name] for name in ['frame', 'desired_member_counts']} for obs in retail])
    if key == 'fc0e45a3:1:76':
        row['remaining_producer_assessment'] = dict(
            output='Original2059 requests[1,1,1].',
            candidate_anchors=[
                'pt_fallen_vandal_spawn106 at1960 enables melee/vandals2/3',
                'pt_fallen_3_spawn107 at1973 is a plausible third-cohort volume',
                'prior melee/vandal cohort current-life completion is a competing cause'],
            reason_not_implemented='107 precedes demand by11.08s while previous-cohort combat continues. Enabling exit at107 would overlap waves. F1 alert/reference-match reports do not establish complete cohort death; no qualified completion linkage was recovered. No timer fitted.')
    if key == '062dd95d:1:7':
        row['remaining_producer_assessment'] = dict(
            output='Original2966 requests[1,1,1] after initial5/6 at2909.',
            candidate_anchors=[
                'goto_hangar objective volume40 at2925',
                'initial5/6 qualified completion (not recovered)',
                'grenade reinforcement volume15 at2972 follows the first demand',
                'main_room16 and fallen_ship17 later belong to boss/ship groups'],
            reason_not_implemented='Cold entry merges gating with initial5/6. Volume40 is earlier phase arrival, not a separated wave witness. Volume15 follows demand. Preserve later ship groups; alert/reference-match is not all-dead.')
    if key == '9243dffb:1:19':
        row['producer_policy'] = dict(
            event='earned divide-second-departure', confidence='bounded reconstruction',
            basis='Second ship path3/passenger2 acknowledgment2460 precedes exact one-member/routing demand2474; source definition and authored point preserved.',
            alternative='Later combat eligibility may have caused original request; no recovered callback or fitted delay.')
    groups.append(row)
assert len(groups) == 65
result = dict(
    catalog='guardian', scope='ordinary guardian-intro161; complete catalog includes extra map/context candidates',
    source_closure_sha256=hashlib.sha256((OUT / 'squad-source-closure.json.gz').read_bytes()).hexdigest(),
    counts=dict(Counter(row['classification'] for row in groups)), groups=groups,
    limits=[
        'Command census is a definition inventory, not execution coverage.',
        'F1 demand, F2 fixed actors, F40 performance, allocation, visibility, damage and death are separate.',
        'No retail F1 demand is not proof of an unused group or automatic spawning.',
        'Extra unresolved source scopes are retained, not enabled indiscriminately.'])
write('squad-wave-inventory.json.gz', result)
print(result['counts'])

texts = {str(path.relative_to(ROOT)): path.read_text()
         for path in (ROOT / 'v2/internal/bap').glob('guardian*.go') if not path.name.endswith('_test.go')}
presentation = []
for key, controller in catalog.items():
    if controller['variant'] not in [5, 6, 11, 40]:
        continue
    presentation.append(dict(
        controller_key=key, name=controller['name'], family=controller['variant'], source_scenes=controller['scenes'],
        definition_command_sites=[{name: command[name] for name in ['site', 'state']}
                                  for command in commands if command['key'] == key],
        other_source_references_unverified=[path for path, text in texts.items() if '"' + controller['name'] + '"' in text],
        status='definition_inventory_only; runtime coverage declared separately'))
write('presentation-inventory.json.gz', dict(
    counts=dict(Counter(row['family'] for row in presentation)), controllers=presentation,
    limits=[
        'Full-family census with no name filter includes music, movies, objective/null sequences and performance.',
        'F6 movie-owned audio is not duplicated as F5 VO; Family11 absent from installed catalog.',
        'Static references alone are not real projector output evidence.']))
