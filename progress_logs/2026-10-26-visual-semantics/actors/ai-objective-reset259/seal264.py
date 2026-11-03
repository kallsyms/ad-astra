"""Seal the finite existing-export search and two-field source plan."""
from pathlib import Path
import hashlib
import json

HERE = Path(__file__).resolve().parent
REPO = HERE.parents[3]


def pin(path):
    raw = path.read_bytes()
    return dict(path=str(path.relative_to(REPO)), bytes=len(raw),
                sha256=hashlib.sha256(raw).hexdigest())


census = json.loads((HERE / 'census260.json').read_text())
joined = json.loads((HERE / 'join261.json').read_text())
geometry = json.loads((HERE / 'geometry263.json').read_text())
scenes = json.loads((REPO / 'v2/internal/bap/content/restoration_sensor_catalog.json').read_text())['scenario']['scenes']
selected = [scene for scene in scenes if any(
    (row['key'], row['variant'], row['index']) == ('7556a7bb', 3, 0)
    for row in scene['sensors'])]
assert len(selected) == 1
assert selected[0]['map_bubble'] == 13 and selected[0]['state_hash'] == 'd3ee6535'

result = {
    'kind': 'finite_static_candidate_search_and_next_experiment',
    'status': 'CPU_source_preparation_no_runtime_or_grade',
    'fields': [
        {'index': 79, 'id': 'go.bap.AIObjectiveInitialState.PolicyRevisions',
         'ast_id': 'sym_0c5eaeeb8931d35fad5b59cf'},
        {'index': 80, 'id': 'go.bap.AIObjectiveInitialState.TriggerRevision',
         'ast_id': 'sym_44d9399f7e22408cde80a8e7'},
    ],
    'census': {
        'existing_relationship_exports': len(census['graphs']),
        'graph_specific_placement_joins': census['placement_count'],
        'declared_config_tags': census['unique_declared_configs'],
        'raw_definition_variants': census['parsed_definition_variants'],
        'missing_raw_configs': len(census['missing']),
        'parse_failures': len(census['failures']),
        'nonnull_candidates': [
            dict(key=row['key'], name=row['name'],
                 config=Path(row['source']['path']).name[:8],
                 trigger_refs=row['nonnull_trigger_refs'])
            for row in joined['candidates']
        ],
    },
    'source_conclusions': [
        'These are primary808004fa authority leaves; no accepted44/57 endpoint supplies a forwarding result.',
        '198fbc compares each authored policy row byte with runtime+124+row*26. A changed byte is stored, explicit subordinate bytes clear and separate row state is initialized. Equality skips this reset. No Boolean-enable meaning.',
        '198fbc compares TriggerRevision at authority+18 with runtime+394; change clears trigger mask word+398 and stores the revision.198d08 later OR-latches qualifying authored trigger refs. No persistentzero claim while a source remains true.',
        '21785c resolves typed Source through2106c0 and returns resolved view+8. Guardian outside geometry alone is insufficient: future readiness must observe that exact source result0 before the clear contrast.',
    ],
    'selected_context': {
        'mission': 'Restoration', 'current': 104, 'map_bubble': 13,
        'state_hash': 'd3ee6535',
        'recipient': '7556a7bb:3:0 obj_hangar_amb_fallen',
        'config': '80cd0067', 'placed_indirect': '80cd005a',
        'scope': 'Production Restoration catalog declares this exact F3 key/schema in Dock13; a private fixture must preserve ordinary mission state and actual binding.',
        'known_assigned_policy_rows': {'north2_squad5': 3, 'south1_squad6': 5},
        'trigger': '7556a7bb:58:36 tv_final_fallback',
        'trigger_slots': [2, 4, 6],
        'source_mask_if_all_three_qualify': '0x54',
        'inside': geometry['preferred_inside'],
        'outside': geometry['preferred_outside'],
        'why_preferred': 'Retained measured Dock104 poses lie11.75m inside and17.55m outside the source prism. Exclusion candidates lack a retained two-sided floor qualification. Actual native source+8 and Current/physics still need qualification.',
    },
    'future_finite_sequence': [
        {
            'leg': 'setup',
            'action': 'Ordinary/earned Dock104 admission; exact installed F3/F58 full handles, source bytes, authored count10 and trigger vector. Use measured floors with fresh physics guards. Observe source+8 and mask during ordinary entry/exit; no field write unless source+8 is0 outside and prior mask contains0x54.',
            'observations': 'Captured full authority, cached row revisions/subtask flags, TriggerRevision/mask, exact resolved source result, cohort identities and continuous original recording.',
        },
        {
            'leg': 'A',
            'action': 'One same-value full authority control with row presence/values and TriggerRevision held; source+8 must remain0.',
            'expected': 'Existing nonzero mask remains latched. Equality control stays distinct from revision change.',
        },
        {
            'leg': 'B80',
            'action': 'Change only TriggerRevision to captured+1 with source+8=0 and full guards held; observe+394/+398.',
            'expected': 'New revision adopted and latched0x54 bits clear without immediate refill. Report sampled latency; later natural entry/refill is separate.',
        },
        {
            'leg': 'B79_if_sensitive',
            'action': 'Only after independently observed nonzero subordinate flags on an exact assigned row, change that one revision to captured+1; hold every other presence/value and TriggerRevision. Prefer row3/north2 only if actual row/cohort joins qualify.',
            'expected': 'Selected cached revision changes; source clears/initializes its subordinate state. If the zero interval is missed or state was already default, report only adoption and leave reset sensitivity open. Rendered movement needs full-owned actor/original attribution; none is guaranteed by source alone.',
        },
        {
            'leg': 'restore',
            'action': 'Restore captured full authority only after known outcomes and fresh guards. Never repeat an uncertain publication.',
            'expected': 'Captured authority restored; cached AI state, latch and actor pose are not rewound. Record these irreversible limits.',
        },
    ],
    'limits': [
        'No runtime lease, staging, controller, field action, fixture build or Go job. CandidateWizard remains primary when its lease returns.',
        'Census covers ten existing exports and available copies, not all installed content.14 declared configs lack raw copies; no universal absence claim.',
        'Three positive configs have exact indirect placement targets and direct runtime/definition ancestry checks; no invented inherited override.',
        'Inside pose was measured in Restoration; outside was measured in Guardian on the same Dock104 map. Fresh Restoration collision/Current qualification precedes any publication.',
        'Geometry alone proves neither membership nor a safe new landing. No synthetic mask, trigger ref, cached task or progression is authored to satisfy readiness.',
        'A shared setup does not transfer grades between these two roles; an insensitive baseline remains open.',
    ],
}
local = ['census260.py', 'census260.json', 'census260.log', 'join261.py',
         'join261.json', 'join261.log', 'native262.json', 'decompile259.txt',
         'geometry263.py', 'geometry263.json', 'geometry263.log', 'seal264.py']
current = ['tools/package_sensor_catalog.py', 'tools/package_encounter_graph.py',
           'tools/package_component_graph.py', 'v2/internal/bap/sensor_initialization.go',
           'v2/internal/bap/content/restoration_sensor_catalog.json',
           'v2/internal/bap/restoration_initialization.go',
           'tools/input_examples/routes/restoration_dock_entry.json',
           'tools/input_examples/routes/guardian_complete.json',
           'notes/mission-initialization-review.md']
result['pins'] = [pin(HERE / name) for name in local] + [pin(REPO / name) for name in current]
output = HERE / 'plan264.json'
output.write_text(json.dumps(result, indent=2) + '\n')
print(json.dumps(pin(output)))
