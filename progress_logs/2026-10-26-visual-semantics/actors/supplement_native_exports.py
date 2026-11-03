#!/usr/bin/env python3
"""Retain every literal export key in the reviewed native/tool source scope."""
import ast
import collections
import hashlib
import json
from pathlib import Path

HERE = Path(__file__).parent
FILES = [
    'tools/package_encounter_graph.py', 'tools/package_component_graph.py',
    'tools/package_expression_vm.py', 'tools/package_placement.py',
    'tools/package_squad_spatial.py', 'tools/rpcs3_enemy_vitality.py',
    'tools/rpcs3_vitality_assist.py', 'tools/offline_actor_record.py',
    'tools/rpcs3_squad_targets.py', 'tools/rpcs3_mission_target.py',
]
CLAIMS = {}

def claims(function, keys, meaning, scenario, units='content dependent; see individual native layout'):
    for key in keys.split():
        CLAIMS[(function, key)] = dict(claimed_meananing=meaning, scenario=scenario, units=units)

claims('damage_profile', 'base_vitality',
       'Authored base vitality before native difficulty/attribute scaling; not final absolute hit points.',
       'native_damage_capacity', 'authored float32 base units')
claims('damage_profile', 'default_damage_scale damage_scale',
       'First matching ordered damage rule supplies scale; absent match uses section default. Zero scale is not a general invulnerability flag.',
       'native_damage_rules', 'float32 multiplier')
claims('damage_profile', 'include_categories exclude_categories include_properties exclude_properties',
       'Four independent category/property gates evaluated by native005ab704; bit ordinals stay unnamed until producer binding.',
       'native_damage_rules', 'category/property bitset ordinals')
claims('damage_profile', 'ignore_included_categories ignore_excluded_categories ignore_included_properties ignore_excluded_properties',
       'Independent native Boolean gate bypass controls for the corresponding include/exclude category/property test.',
       'native_damage_rules', 'Boolean')
claims('damage_profile', 'vitality_threshold crossing_mode crossing_direction once_per_component',
       'Response crossing threshold; modes0/1 decrease,2/3 increase, and1/3 latch once per component. Response names do not supply direction.',
       'native_damage_response', 'normalized vitality threshold; four discrete modes')
claims('damage_profile', 'processing_priority section_index',
       'Native shield sections process in descending signed priority; section index is local. A zero scale shield consumes damage instead of passing it through.',
       'native_shield_priority', 'signed16 priority, unsigned16 local section index')
claims('damage_profile.response_actions', 'request_death suppress_if_already_dead',
       'Response flagbit0 requests native death; native00442468 suppresses a duplicate on an already dead owner. This is not immunity.',
       'native_death_request', 'Boolean')
claims('damage_profile.response_actions', 'section_hash percentage_points',
       'Native00442468 subtracts percentage_points/100 from named section current fraction, clamps at zero, then applies response.',
       'native_section_reduction', 'definition hash; percentage points')
claims('damage_profile.response_actions', 'use_damage_instigator',
       'Controls creation attribution to damage instigator; attachment target remains the damaged entity.',
       'native_response_entity', 'Boolean')
claims('damage_profile.response_actions', 'child_slot',
       'Retained child slot replaced by native0043ae6c; independent of entity resource and attribution.',
       'native_response_entity', 'unsigned local child ordinal')
claims('damage_profile', 'kind',
       'Section kind separates ordinary vitality storage from shield storage; exact kind domain beyond audited0/1 remains unresolved.',
       'native_damage_capacity', 'byte enum; audited0/1')
claims('damage_impulse', 'base_damage',
       'Authored pair of hit damage values before native level, attribute and section-rule scaling, not final damage fractions.',
       'native_damage_impulse', 'two float32 authored damage units')
claims('damage_impulse', 'category properties',
       'Hit category byte and property bitset supplied to separate native section rule evaluation; per-ordinal game labels remain unresolved.',
       'native_damage_impulse', 'category byte; property ordinals0..255')
claims('damage_impulse', 'mode body_requires_full_shields shield_requires_full_body carry_unused_body_to_shield body_amount shield_amount',
       'Vitality restoration behavior80802976: modes0/1/2/3 select unconditional/full-shield/full-body/carry-unused-body policies; amounts use effective section scale and maximum clamp.',
       'native_restoration', 'mode0..3; authored float32 restoration units')
claims('damage_impulse', 'result_flag_4 result_flag_8',
       'Named by native result bit only; exact game consequence not recovered, despite bit positions being established.',
       'native_restoration_unresolved', 'Boolean result flags; semantic intent unresolved')
claims('status_patterns', 'activation periodic interval_seconds',
       'Activation dispatches one pattern; periodic interval is converted to native ticks before modulo dispatch. It is invocation cadence, not spawned entity lifetime.',
       'native_status_cadence', 'seconds converted through native clock')
claims('parse_ai_policies', 'row selector firing_area_sets',
       'AI policy row selects a hash slot and authored firing-area sets; selector and row are separate ordinals.',
       'squad_routing', 'row/selector local ordinals and sensor references')
claims('firing_area_resources', 'minimum maximum vertices triangles',
       'Authored AI firing-area geometry and indexed polygon faces; not player collision or safe landing support.',
       'native_ai_geometry', 'world/source float3 bounds and vertices; triangle vertex ordinals')
claims('firing_area_resources', 'component_ordinal area_ordinal area',
       'Set membership retains resource component and area ordinals; only component0 resolves locally.',
       'native_ai_geometry', 'unsigned local ordinals')
claims('parse_pattern.actions', 'invert operator predicates on_true on_false',
       'Conditional action predicates preserve inversion and all/any composition; separate child action branches execute for true/false.',
       'native_pattern_condition', 'Boolean inversion; operator0all/1any')
claims('parse_pattern.actions', 'comparison_code comparison compared_lane absolute_tolerance',
       'Native expression comparison selects six comparisons on float4 lane0; approximate equality/inequality tolerance is0.0010000000474974513.',
       'native_pattern_comparison', 'code0..5; lane0; absolute tolerance')
claims('parse_pattern.actions', 'target_source context_source empty_context_runs_once',
       'Rebind-context action sources input targets or context actor08/0c; an empty selected context still invokes child once.',
       'native_pattern_context', 'source code0..2; Boolean empty behavior')
claims('parse_pattern.actions', 'include_players include_iterator_1',
       'Entity selection includes explicit player collection and a distinct unresolved iterator category1; category1 is not named all players.',
       'native_pattern_targets', 'Boolean collection switches')
claims('parse_pattern.actions', 'aggregate_targets run_with_empty_targets query_category radius center_offset',
       'Spatial target query configuration; query category still needs iterator type-registry proof and radius/center require owning context transform.',
       'native_pattern_targets', 'Boolean switches; native category; source float radius/offset')
claims('parse_pattern.actions', 'fraction minimum maximum',
       'Partition-target-quota fraction and min/max bounds; ranking remains explicitly unresolved.',
       'native_pattern_partition', 'float fraction and unsigned counts')
claims('parse_pattern.actions', 'set_duration set_rate rate duration_expression',
       'Native timer command enables independent duration/rate updates. Rate byte meaning requires timer consumer proof.',
       'native_pattern_timer', 'Boolean update switches; byte rate; contextual duration expression')
claims('proximity_device', 'enabled authored_hold_value query_radius optional_query_volume_offset position_records',
       'Native local unit-proximity device requests; hold uses native clock conversion and must not be called seconds. Authored position records require provider and placement composition.',
       'native_proximity_device', 'Boolean, authored hold float, source radius, optional volume ref, position records')
claims('placement', 'rotation position',
       'Authored placement quaternion and float3 position, not proof that an entity is active or that point supports a player.',
       'native_actor_placement', 'quaternion float4 and source position float3')
claims('placement', 'device_group',
       '808028fa initializer string resolves a named map device group, not a numeric device identifier.',
       'native_device_group', 'string')
claims('placement', 'component_index',
       'Typed per-placement initializer selects exact entity component ordinal, not arbitrary bytes in shared definition.',
       'native_actor_placement', 'unsigned component ordinal')
claims('placement', 'identity_hashes',
       'Five independent AI initializer identity roles; +10/+14 fall back to base AI on811c9dc5, later roles inherit predecessors. They are not all combatant names.',
       'combat_identity', 'five definition hashes')
claims('placement', 'slot_hash choice_hash selector_hash',
       'Named-choice initializer matches slot, validates choice and falls back to slot default; presentation roles remain unnamed.',
       'native_named_choice', 'definition hashes; per-content choices unresolved')
claims('placement_sources', 'position rotation radius axis extent',
       'Authored direct point or bounded placement region geometry. Dynamic population/selection and external source overrides remain separate.',
       'squad_placement', 'source float3 position/axis, quaternion, radius/extent')
claims('ai_interface', 'fallback_graph named_inputs',
       'Fallback graph admitted only when no named input graph has replacement flag; named input graphs are separate from default graph.',
       'native_ai_graph', 'graph ordinal and named input table')
claims('ai_interface', 'performance_categories',
       'Authored AI performance category/action tables; hashes supply identity but not recovered natural-language action intent.',
       'native_ai_graph', 'content-specific category and action hashes')
claims('component', 'writable_slot writable_names native_input_names',
       'Writable expression index is separate from getter names; a valid getter name alone does not grant write access.',
       'actor_named_arguments', 'signed local writable slot; scoped name tables')
claims('contextual_expression', 'actor_context',
       'Native00c0be88 selects current target or context actor08/0c for named float4 inputs; absent actor context leaves zero.',
       'native_pattern_context', 'context0current target,1actor08,2actor0c')
claims('inspect', 'limits',
       'Guarded player component limit tuple: measured shield and body maxima; raising limits differs from clearing damage fractions and does not prove invincibility.',
       'native_player_limits', 'float32 absolute component limits; supported baseline82.5/82.5/85/85 or65/65/85/85')
claims('read_squad', 'position',
       'Current actor member position read under exact squad, actor-handle and entity-owner guards. Membership alone is not life and position is not a safe player landing.',
       'native_actor_placement', 'float3 current world position')
claims('read', 'fractions',
       'Enemy component remaining fractions from independent authority/local storage; raw write bypasses native damage callbacks.',
       'native_enemy_remaining', 'normalized remaining0..1')

class ExportVisitor(ast.NodeVisitor):
    def __init__(self, path):
        self.path = path
        self.scope = []
        self.keys = []

    def visit_FunctionDef(self, node):
        self.scope.append(node.name)
        self.generic_visit(node)
        self.scope.pop()

    visit_AsyncFunctionDef = visit_FunctionDef

    def add(self, key, node, mechanism):
        if isinstance(key, str):
            self.keys.append((self.path, '.'.join(self.scope), key, node.lineno, mechanism))

    def visit_Call(self, node):
        is_dict = isinstance(node.func, ast.Name) and node.func.id == 'dict'
        is_update = isinstance(node.func, ast.Attribute) and node.func.attr == 'update'
        if is_dict or is_update:
            for item in node.keywords:
                if item.arg:
                    self.add(item.arg, item, 'dict_keyword' if is_dict else 'update_keyword')
        self.generic_visit(node)

    def visit_Dict(self, node):
        for key in node.keys:
            if isinstance(key, ast.Constant):
                self.add(key.value, key, 'dict_literal')
        self.generic_visit(node)

    def visit_Subscript(self, node):
        if isinstance(node.ctx, ast.Store) and isinstance(node.slice, ast.Constant):
            self.add(node.slice.value, node, 'subscript_assignment')
        self.generic_visit(node)

fields = []
sources = []
for path in FILES:
    source = Path(path).read_bytes()
    tree = ast.parse(source, filename=path)
    visitor = ExportVisitor(path)
    visitor.visit(tree)
    sources.append(dict(path=path, sha256=hashlib.sha256(source).hexdigest(),
                        parse_status='ok', literal_export_occurrences=len(visitor.keys)))
    for file, function, key, line, mechanism in visitor.keys:
        identity = '\0'.join([file, function, key, str(line), mechanism])
        row = dict(id='pyexport_' + hashlib.sha256(identity.encode()).hexdigest()[:24],
                   source=dict(path=file, line=line), function=function, key=key,
                   export_mechanism=mechanism, native_visual_status='not_run_current_task')
        claim = CLAIMS.get((function, key))
        if claim:
            row.update(claim)
            row['claimed_meaning'] = row.pop('claimed_meananing')
            row['classification'] = ('unresolved_named_native_claim' if
                ('unresolved' in row['scenario'] or key in {'result_flag_4', 'result_flag_8'})
                else 'native_named_claim_requires_causal_trial')
        elif key.startswith('unknown'):
            row['classification'] = 'excluded_unresolved_numeric_name'
            row['reason'] = 'Numeric/unknown name preserves bytes without a claimed game meaning.'
        elif file.endswith('package_expression_vm.py'):
            row['classification'] = 'shared_expression_ir_or_diagnostic_math'
            row['reason'] = 'Root classified generic float4 math opcodes/IR as algorithmic supporting RE, without mandatory visual trials. Named visible consumers remain individually scoped; previews do not prove native rounding.'
        elif key in {'offset', 'schema', 'sha256', 'filename', 'class_id', 'size', 'native_consumer', 'native_handler', 'native_query', 'native_update', 'entity_field_offset', 'tag', 'name', 'name_hash', 'entity', 'resource', 'template', 'template_offset', 'component_resource', 'component_index', 'definition_view_offset', 'runtime_offset', 'view_offset', 'scope_hash', 'guid', 'hash_bucket', 'export_index', 'interface_metadata', 'native_class_reference'}:
            row['classification'] = 'source_identity_or_layout_metadata'
            row['reason'] = 'Source/native identity or layout locator; per-content values are a separate pending scope, not universal gameplay labels.'
        elif key in {'unresolved', 'limits', 'reason', 'compatible_initializer', 'inheritance', 'native_size', 'status', 'time', 'pid', 'starttime', 'owner', 'handle', 'uuid', 'component', 'before', 'after', 'writes', 'requested', 'seconds', 'error'}:
            row['classification'] = 'offline_provenance_diagnostic_or_guard'
            row['reason'] = 'Analysis qualification, process/write ownership or diagnostic metadata; no independent native visual effect claim.'
        elif function in {'activity_points', 'spawn_points'}:
            row['classification'] = 'transferred_environment_or_presentation'
            row['owner'] = 'visual_semantics_environment' if function == 'spawn_points' else 'visual_semantics_presentation'
            row['reason'] = 'Player spawn/world transform or HUD waypoint metadata; actor collision/activation is a separate claim.'
        else:
            row['classification'] = 'structural_or_unresolved_export_name'
            row['reason'] = 'Container, source role, typed IR or currently unresolved native meaning. Retained explicitly; not declared visually verified.'
        fields.append(row)

# Enum dictionaries have their full recovered value domains retained, including
# separate aliases to the same handler. Unnamed numeric cases remain unknown.
enums = [
    dict(id='nativeenum.damage_crossing_mode', source='tools/package_encounter_graph.py:225',
         scenario='native_damage_response', values=[dict(value=v, label=label,
         native_visual_status='not_run_current_task') for v,label in [(0,'decreasing'),(1,'decreasing_once_per_component'),(2,'increasing'),(3,'increasing_once_per_component')]]),
    dict(id='nativeenum.restoration_mode', source='tools/package_encounter_graph.py:108',
         scenario='native_restoration', values=[dict(value=v, label=label,
         native_visual_status='not_run_current_task') for v,label in [(0,'unconditional'),(1,'body_requires_full_shields'),(2,'shield_requires_full_body'),(3,'carry_unused_body_to_shield')]]),
    dict(id='nativeenum.pattern_comparison', source='tools/package_encounter_graph.py:424',
         scenario='native_pattern_comparison', values=[dict(value=v, label=label,
         native_visual_status='not_run_current_task') for v,label in enumerate(['approximately_equal','not_approximately_equal','less_or_equal','greater_or_equal','less','greater'])]),
    dict(id='nativeenum.pattern_conditional_operator', source='tools/package_encounter_graph.py:435',
         scenario='native_pattern_condition', values=[dict(value=v, label=label,
         native_visual_status='not_run_current_task') for v,label in [(0,'all'),(1,'any')]]),
    dict(id='nativeenum.pattern_context_source', source='tools/package_encounter_graph.py:456',
         scenario='native_pattern_context', values=[dict(value=v, label=label,
         native_visual_status='not_run_current_task') for v,label in [(0,'context_actor_08'),(1,'input_targets'),(2,'context_actor_0c')]]),
    dict(id='nativeenum.expression_actor_context', source='tools/package_expression_vm.py:172',
         scenario='native_pattern_context', values=[dict(value=v, label=label,
         native_visual_status='not_run_current_task') for v,label in [(0,'current_target'),(1,'context_actor_08'),(2,'context_actor_0c')]]),
]

result = dict(format_version=1, scope='Every literal dict/update/subscript export key in all listed actor/combat/native helper files; mathematical/source metadata is explicitly classified.',
              current_native_acceptance='none', sources=sources, fields=fields, enums=enums,
              counts=dict(source_files=len(sources), literal_export_occurrences=len(fields),
                          classifications=dict(collections.Counter(row['classification'] for row in fields)),
                          enum_groups=len(enums), enum_cases=sum(len(enum['values']) for enum in enums)))
(HERE / 'native-export-inventory.json').write_text(json.dumps(result, indent=2) + '\n')
print(json.dumps(result['counts'], indent=2))
