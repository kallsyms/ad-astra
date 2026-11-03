#!/usr/bin/env python3
"""Attach the pinned AST IDs and retain all reviewed declaration dispositions."""
import collections
import hashlib
import json
from pathlib import Path

HERE = Path(__file__).parent
BASE = HERE.parent / 'inventory'
inv = json.loads((HERE / 'inventory.json').read_text())
rows = [json.loads(line) for line in (BASE / 'go-symbols.jsonl').read_text().splitlines()]
index = {(row['location']['file'], row.get('owner'), row['name']): row
         for row in rows if row['kind'] == 'struct_field'}
types = {(row['location']['file'], row['name']): row for row in rows
         if row['kind'] in ('type_definition', 'type_alias')}
constants = {(row['location']['file'], row['name']): row for row in rows
             if row['kind'] == 'constant'}
for field in inv['fields']:
    if not field['id'].startswith('go.'):
        continue
    key = (field['source']['path'], field['type'], field['field'])
    match = index.get(key)
    if match:
        field['ast_id'] = match['id']
        field['source']['line'] = match['location']['line']
        field['go_type'] = match['type']
    elif field['type'] == 'ActorArgumentCommand':
        inherited = index[(field['source']['path'], 'ActorRouteArgument', field['field'])]
        field['ast_id'] = types[(field['source']['path'], 'ActorArgumentCommand')]['id']
        field['inherited_field_ast_id'] = inherited['id']
        field['source']['line'] = types[(field['source']['path'], 'ActorArgumentCommand')]['location']['line']
    else:
        raise ValueError(f'Unmatched production field {key}')

# Correct key/value unions use independently decoded native schema IDs.
key_schemas = [0x80800547, 0x8080047d, 0x80800716, 0x8080040b, 0x80800842,
               0x80800335, 0x8080079f, 0x8080051e, 0x80800661, 0x808008d3]
key_names = ['ActorReferenceCommand', 'ActorHashCommand', 'ActorRealCommand',
             'ActorReferenceCommand', 'ActorEmptyCommand', 'ActorPairCommand',
             'ActorToggleCommand', 'ActorArgumentCommand', 'ActorReferenceCommand',
             'ActorPerformanceCommand']
for enum in inv['enums']:
    if enum['id'] == 'enum.ActorCommandKeySchema':
        enum['values'] = [dict(value=i, label=name, schema=f'{schema:08x}',
                               native_visual_status='not_run_current_task')
                          for i, (name, schema) in enumerate(zip(key_names, key_schemas))]
        enum['source'] = 'tools/offline_actor_record.py:65; v2/internal/bap/actor_sensor_state.go:96'
        enum['value_namespace'] = 'native zero-based tagged key selector; wire is selector+1'
        enum['scope_note'] = 'All 10 branches retained; only Toggle/Argument names currently carry recovered behavioral claims. Other branch intent remains unresolved.'
    elif enum['id'] == 'enum.ActorCommandEmptyValue':
        enum['id'] = 'enum.ActorCommandValueSchema'
        enum['values'] = [dict(value=i, label=name, schema=schema,
                               native_visual_status='not_run_current_task')
                          for i, (name, schema) in enumerate([
                              ('ActorEmptyValue', '808007b3'), ('ActorEmptyValue', '80800453'),
                              ('ActorQuantizedValue', '8080046b')])]
        enum['value_namespace'] = 'native zero-based tagged value selector; wire is selector+1'
        enum['scope_note'] = 'Quantized branch Code has an 11-bit domain0..2047; no semantic enum labels or visible units are recovered.'
    enum['ast_ids'] = sorted({row['id'] for row in rows if row['kind'] == 'constant'
                              and any(value['label'] == row['name'] for value in enum['values'])})

by_ast = collections.defaultdict(list)
for field in inv['fields']:
    if field.get('ast_id'):
        by_ast[field['ast_id']].append(field)
source_files = {source['path'] for source in inv['sources']}
candidate_rows = [json.loads(line) for line in (BASE / 'actors-candidates.jsonl').read_text().splitlines()]
review = {row['id']: row for row in candidate_rows}
review.update({row['id']: row for row in rows if row['location']['file'] in source_files})
# These source files are direct native consumers/publication paths, not just
# filename matches. Every declaration in them receives a disposition below.
consumer_files = {
    'v2/internal/bap/public_ambient_policy.go', 'v2/internal/bap/public_monitor_ambush.go',
    'v2/internal/bap/mission_command_application.go', 'v2/internal/bap/story_projection.go',
    'v2/internal/bap/mission_population_catalog.go', 'v2/internal/bap/squad_population.go',
    'v2/internal/bap/actor_named_arguments.go', 'v2/internal/bap/object_device_commands.go',
    'v2/internal/bap/device_controller_sense.go', 'v2/internal/bap/authored_strike_input.go',
    'v2/internal/bap/authored_strike_capture.go', 'v2/internal/bap/mission_stats.go',
    'v2/internal/bap/mission_death_input.go', 'v2/internal/bap/mission_player_lifecycle.go',
    'v2/internal/bap/crotas_end_hall.go', 'v2/internal/bap/blighted_chalice_miasma.go',
    'v2/internal/bap/fallen_saber_population.go', 'v2/internal/bap/mission_shotgun.go',
}
review.update({row['id']: row for row in rows if row['location']['file'] in consumer_files})
presentation_types = {'HardWipeState', 'PerformanceInitialState', 'CinematicIncident',
                      'ObjectiveAbandonIncident', 'GhostInteractionReport'}
environment_types = {'GlobalActivityState', 'ActivityDescriptor', 'ActivityOptionalIndex',
                     'ActivityVariableValue', 'ActivityVariable', 'SensorInitialDefinition',
                     'PlayerSensorRecord', 'PlayerSensorObservation', 'PlayerCore'}

def disposition(row):
    linked = by_ast.get(row['id'], [])
    if linked:
        return dict(disposition='inventoried', semantic_ids=[field['id'] for field in linked],
                    reason='Exact pinned AST declaration retained in actors inventory.')
    owner, name, file = row.get('owner', ''), row['name'], row['location']['file']
    if owner in presentation_types or name in presentation_types:
        return dict(disposition='transferred_presentation', owner='visual_semantics_presentation',
                    reason='Presentation, cinematic, timer, darkness/revive or menu binding; actor consequences remain cross-referenced.')
    if owner in environment_types or name in environment_types or file.endswith('global_activity_state.go'):
        return dict(disposition='transferred_environment', owner='visual_semantics_environment',
                    reason='World/load/readiness or generic activity-variable representation; actors retains Tier/AIAggression behavioral cases.')
    if name.startswith(('Unknown', 'Field')):
        return dict(disposition='excluded_unresolved_numeric_name',
                    reason='Numeric spelling carries no semantic gameplay claim; no meaning invented.')
    if row['kind'] == 'constant':
        if any(name == value['label'] for enum in inv['enums'] for value in enum['values']):
            return dict(disposition='inventoried_enum_value',
                        reason='Named enum value retained with its individual current-run status.')
        if name in {'raidShieldHidden', 'raidShieldVisible'}:
            return dict(disposition='inventoried_contextual_device_target',
                        reason='Contextual normalized target aliases tested under f4_channels; does not name a universal native channel polarity.')
        if name.startswith(('activityVariableTier', 'activityVariableAIAggression')):
            return dict(disposition='inventoried_schema_kind',
                        reason='Named activity-variable kind; all four encoded values receive separate behavioral cases.')
        if row.get('value_kind') == 'String' or 'Phase' in name or name.startswith('publicEvent') or name.startswith('warsat'):
            return dict(disposition='server_policy_or_content_constant',
                        reason='Reconstruction timing/phase/content identity; not an independent recovered native enum. See source scope and occurrence/capture scenarios.')
        return dict(disposition='content_identity_or_protocol_bound',
                    reason='Authored hash, source registry, event identity, codec capacity or implementation bound; not a standalone visible semantic field.')
    if row['kind'] in ('type_definition', 'type_alias'):
        return dict(disposition='structural_type_or_policy',
                    reason='Type/container declaration; its named fields/enum cases are independently inventoried or explicitly classified in this scope review.')
    if owner.startswith(('native', 'committed', 'earned', 'publishedActor', 'passengerSquad', 'missionPassenger')):
        return dict(disposition='server_lifecycle_proof_alias',
                    reason='Retained observation/admission bookkeeping aliases existing actor/squad generation, cohort and availability cases; no independent native control is transmitted.')
    if owner.startswith(('publicMonitorAmbushPublished', 'publicMonitorAmbushWrite')):
        return dict(disposition='server_publication_receipt',
                    reason='Whole-write authority/ownership receipt, not a native gameplay parameter; generation and actual encounter allocation are independently tested.')
    if name and name[0].islower() or '.literal@' in owner or '.func@' in owner:
        return dict(disposition='server_bookkeeping_or_local_structure',
                    reason='Private receipt, cache, decoder local or procedural holder; source declaration retained without inventing an independent native visual effect.')
    if owner in {'patrolPublicEvent', 'publicEventSite', 'publicEventPublication', 'publicEventController', 'publicEventMonitorObservation', 'publicEventCaptureObservation', 'patrolPublicEvents'}:
        return dict(disposition='server_event_policy_or_projection',
                    reason='Persistent reconstruction/occurrence/transport/presentation state. Native capture/occupancy/waves receive causal tests; percentages and HUD bindings are presentation-owned. Individual sites remain content scope.')
    if owner.startswith(('missionStats', 'missionPlayerLifecycleEvidence', 'missionDeathAdmission')):
        return dict(disposition='server_lifecycle_or_statistics',
                    reason='Owned death/kill/respawn admission or persisted statistics; causal terminal/respawn trial and presentation counter cross-link cover visible consequence.')
    return dict(disposition='content_binding_or_server_policy',
                reason='Authored catalog identity, scene placement, admission guard or reconstruction policy; no independent universal native visual control claimed. See linked population, capture, device and lifecycle cases.')

scope = []
for row in sorted(review.values(), key=lambda value: (value['location']['file'], value['location']['line'], value['kind'], value['name'])):
    record = dict(ast_id=row['id'], kind=row['kind'], source=row['location'],
                  owner=row.get('owner', ''), name=row['name'])
    record.update(disposition(row))
    scope.append(record)
(HERE / 'ast-scope.jsonl').write_text(''.join(json.dumps(row, sort_keys=True) + '\n' for row in scope))
inv['ast_reconciliation'] = dict(path='ast-scope.jsonl', reviewed_declarations=len(scope),
    candidate_declarations=len(candidate_rows), candidate_declarations_classified=sum(row['id'] in review for row in candidate_rows),
    dispositions=dict(collections.Counter(row['disposition'] for row in scope)),
    caveat='This lane review is explicit declaration coverage, not dynamic acceptance; global unresolved source tail remains root-owned.')
inv['counts']['enum_cases'] = sum(len(enum['values']) for enum in inv['enums'])
inv['counts']['classification'] = dict(collections.Counter(field.get('classification', 'claimed_semantic_field') for field in inv['fields']))
inv['unresolved'] = [item for item in inv['unresolved'] if item != 'AST reconciliation with infrastructure exhaustive roster remains pending.']
inv['unresolved'].append('Global all-source unresolved declaration tail remains root-owned; this lane adds explicit coverage for900 broad candidates plus direct consumers.')
(HERE / 'inventory.json').write_text(json.dumps(inv, indent=2) + '\n')
print(json.dumps(inv['ast_reconciliation'], indent=2))
