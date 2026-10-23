"""Account for every scoped F1 producer without equating catalogue membership to activation."""
import collections
import gzip
import json
from pathlib import Path

ROOT = Path(__file__).parent
source = json.load(gzip.open(ROOT / 'source-closure.json.gz'))
catalog = json.loads((ROOT / 'source-controller-inventory.json').read_text())['controllers']
definitions = {row['tag']: row for row in source['definitions']}
controllers = collections.defaultdict(list)
for row in source['controllers']:
    if row['variant'] == 1:
        controllers[f'{row["key"]}:1:{row["index"]}'].append(row)
demands = collections.defaultdict(list)
for row in json.loads((ROOT / 'restoration_retail_squad_demands.json').read_text()):
    key = row['sensor']
    identity = f'{key["key"]:08x}:1:{key["index"]}'
    fields = row['native_fields']
    demands[identity].append({'frame': row['frame'], 'counts': row['desired_member_counts'],
                              'generation_present': fields[5]['Present'], 'generation_word': fields[5]['Value'],
                              'spawn_seed_present': fields[6]['Present'], 'spawn_seed_word': fields[6]['Value']})
rows = []
for key, variants in sorted(controllers.items()):
    source_row = next(row for row in variants if row.get('squad_definition'))
    registry, _, index = key.split(':')
    index = int(index)
    scopes = catalog[key]['scenes']
    definition = definitions[source_row['squad_definition']]
    if registry == 'b41e2f1d' and index in (2, 4, 6, 8):
        category, policy = 'used', 'Original ordinary fixed Riksis/support cohorts; parent zero demand does not suppress separately enabled F2 actors. Support4/6/8 reuse fixed slots for two independently observed BODY thresholds.'
    elif registry == '7556a7bb' and index in (5, 6):
        category, policy = 'used', 'Original Dock constructor desired counts [3,2]/[2,2], routing and qualified active-to-clear gates remain unchanged.'
    elif registry in ('7556a7bb', 'b41e2f1d'):
        category, policy = 'unresolved', 'Authored Dock alternative observed unallocated in ordinary constructor; no positive activation in bounded hardware. Extra difficulty/route/native predicates not recovered; do not enable by name.'
    elif registry == 'd7f68da0' and index in (30, 46):
        category, policy = 'unresolved', 'Source-qualified public ambush: own F28 monitor enter aligns with demand changes. Shared follow-up owns cumulative quota, retained generation and timer/cap policy; not tied to mission network/dock.'
    elif any(scene['map_bubble'] == 7 for scene in scopes):
        category, policy = 'ambient', 'Shared Steppes context retained. Existing auxiliary public-world producer has a reviewed allowlist plus separate legacy ambientSquadName fallback; not a mission encounter or a parity claim for recorded demand.'
    elif 'event' in source_row['name'] or 'patrol' in source_row['name']:
        category, policy = 'variant-only', 'Shared public-event/patrol producer retained in broad Cosmodrome catalogue; its event admission is outside ordinary Restoration. Name classifies context only, not a recovered activation predicate.'
    else:
        category, policy = 'unused', 'Scoped to another Cosmodrome map/context outside the reviewed ordinary Steppes→Dock route. Static catalogue membership does not activate it.'
    rows.append({'key': key, 'name': source_row['name'], 'category': category, 'policy': policy,
                 'scopes': scopes, 'source_rows': variants, 'squad_definition': source_row['squad_definition'],
                 'definition_sha256': definition['sha256'], 'member_categories': definition.get('members', []),
                 'candidate_placements': definition.get('candidate_placements', []),
                 'original_demands': demands[key]})
result = {'unique_squads': len(rows), 'scoped_rows': sum(len(v) for v in controllers.values()),
          'unique_definitions': len({row['squad_definition'] for row in rows}),
          'categories': dict(collections.Counter(row['category'] for row in rows)), 'rows': rows,
          'limits': ['Accounting classification is not a native callback claim.',
                     'Other-map unused and public-event variant classifications do not assert that those groups never occur elsewhere.',
                     'Public auxiliary captures and private fixed-actor contracts remain separate.']}
assert len(rows) == 385 and len({row['squad_definition'] for row in rows}) == 379
(ROOT / 'squad-wave-inventory.json.gz').write_bytes(gzip.compress((json.dumps(result, indent=2) + '\n').encode(), mtime=0))
print(json.dumps({key: value for key, value in result.items() if key != 'rows'}))
