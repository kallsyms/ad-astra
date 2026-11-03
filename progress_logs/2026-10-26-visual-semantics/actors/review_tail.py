#!/usr/bin/env python3
"""Classify every coordinator-assigned tail ID with retained source evidence."""
import collections
import hashlib
import json
from pathlib import Path

HERE = Path(__file__).parent
BASE = HERE.parent / 'inventory'
rows = [json.loads(line) for line in (BASE / 'actors-tail-review.jsonl').read_text().splitlines()]
ast = {row['id']: row for row in [json.loads(line) for line in (BASE / 'go-symbols.jsonl').read_text().splitlines()]}
inv = json.loads((HERE / 'inventory.json').read_text())
inventoried = {field.get('ast_id'): field['id'] for field in inv['fields'] if field.get('ast_id')}
files = {row['file'] for row in rows}
source_review = []
for file in sorted(files):
    data = Path(file).read_bytes()
    source_review.append(dict(path=file, sha256=hashlib.sha256(data).hexdigest(),
        review_basis='Pinned AST declaration, source comments and the actual consumer/publication role; per-content rows do not establish native behavior.'))

# Exact ownership handoffs follow source responsibilities reviewed with peers.
equipment = {
 'v2/internal/bap/equipment_record.go', 'v2/internal/bap/import_account.go',
 'v2/internal/bap/quest_persistence.go', 'v2/internal/bap/quest_progression.go',
 'v2/internal/bap/quest_update.go', 'v2/internal/bap/talent_upgrade.go',
 'v2/internal/bap/mission_progression_baseline.go',
}
environment = {
 'v2/internal/bap/destination_sensors.go', 'v2/internal/bap/entity_authority.go',
 'v2/internal/bap/entity_slots.go', 'v2/internal/bap/mission_group.go',
 'v2/internal/bap/mission_group_epoch_wire.go', 'v2/internal/bap/mission_load.go',
 'v2/internal/bap/mission_snapshot_publication.go', 'v2/internal/bap/peer_publication.go',
 'v2/internal/bap/public_mission_authority.go', 'v2/internal/bap/resource_lifecycle.go',
 'v2/internal/bap/service_select_request.go', 'v2/internal/bap/story_generation.go',
 'v2/internal/bap/tower_admission_wait.go', 'v2/internal/bap/tower_entity_epoch.go',
 'v2/internal/bap/tower_players.go', 'v2/internal/bap/tower_recovery.go',
 'v2/internal/bap/tower_sensor_ownership.go', 'v2/internal/bap/tower_shared_state.go',
 'v2/internal/bap/wolves_gambit_preload.go', 'v2/internal/bap/legacy_earth_restore.go',
}
nonvisual = {
 'v2/internal/bap/auth.go', 'v2/internal/bap/frame.go', 'v2/internal/bap/metrics.go',
 'v2/internal/bap/protocol_values.go', 'v2/internal/bap/schema_bits.go',
 'v2/internal/bap/selected_schema.go', 'v2/internal/bap/trace.go',
 'v2/internal/bap/sensor_initialization_records.go', 'v2/internal/bap/sensor_publication_snapshot.go',
}
# A local alias is tied to a reviewed canonical semantic field and case.
aliases = {
 'Count': ('go.bap.SquadSensorState.DesiredMemberCounts', 'squad_population'),
 'Counts': ('go.bap.SquadSensorState.DesiredMemberCounts', 'squad_population'),
 'Selector': ('go.bap.missionPopulation.Selector', 'squad_routing'),
 'Attachment': ('go.bap.SquadSensorState.ObjectiveAttachment', 'squad_routing'),
 'CandidateSet': ('go.bap.SquadMemberSelection.CandidateSet', 'squad_candidates'),
 'selector': ('go.bap.missionPopulation.Selector', 'squad_routing'),
 'attachment': ('go.bap.SquadSensorState.ObjectiveAttachment', 'squad_routing'),
 'enabled': ('go.bap.ObjectInitialState.Enabled', 'object_allocation'),
 'Target': ('go.bap.DeviceChannelTarget.Target', 'f4_channels'),
}
quantity_constants = {
 'collectibleRespawnDelay': ('collectible_respawn_policy', 'Named elapsed delay before a claimed public collectible becomes eligible for reallocation; no universal native respawn rate.'),
 'patrolCombatKills': ('patrol_completion_policy', 'Reconstructed number of actual qualified kills required by the patrol combat objective.'),
 'patrolScanDuration': ('patrol_completion_policy', 'Reconstructed scan elapsed interval used after actual scan interaction; distinct from native Ghost scan duration.'),
 'upperSeconds': ('echo_wall_policy', 'Reconstructed upper moving-wall phase interval; not recovered retail motion speed.'),
 'interiorSteps': ('echo_wall_policy', 'Reconstructed finite interior step count; each wall still needs its own current-revision endpoint observation.'),
 'crotasEndOversoulDuration': ('hazard_holder', 'Reconstructed encounter duration for the Oversoul policy; actual damage and visible countdown are separate.'),
}
quantity_fields = {
 ('publicMonitorAmbushBinding', 'Increment'): ('public_population_policy', 'Per-category added demand from one qualified monitor entry.'),
 ('publicMonitorAmbushState', 'Inside'): ('public_population_policy', 'Retained entry-edge gate; continued occupancy does not repeatedly request demand.'),
 ('publicMonitorAmbushState', 'Consumed'): ('squad_observation', 'Depleted spawn quota, including retirement or failed spawns; not personal kills.'),
 ('publicMonitorAmbushState', 'Generation'): ('squad_generation', 'Current allocation generation for qualified monitor ambush feedback.'),
 ('patrolMissionState', 'Progress'): ('patrol_completion_policy', 'Reconstructed accepted objective progress; real qualifying interactions/kills are required.'),
 ('patrolMissionState', 'ScanStartedAt'): ('patrol_completion_policy', 'Actual scan interaction starts the retained policy clock; source timestamp alone is not scan completion.'),
 ('publicCollectibleState', 'RespawnAt'): ('collectible_respawn_policy', 'Next policy reallocation time for the current claimed collectible.'),
 ('publicCollectibleState', 'Claimed'): ('collectible_respawn_policy', 'World claim retires physical availability; inventory grant receipt is separate.'),
}

result = []
for assigned in rows:
    row = ast[assigned['id']]
    file, owner, name = assigned['file'], row.get('owner',''), row['name']
    record = dict(ast_id=row['id'], source=row['location'], kind=row['kind'], owner=owner, name=name)
    if row['id'] in inventoried:
        record.update(disposition='already_inventoried', semantic_id=inventoried[row['id']], reason='Exact declaration already retained in primary actor inventory.')
    elif (owner, name) in quantity_fields:
        case, meaning = quantity_fields[(owner, name)]
        record.update(disposition='named_quantity_policy_requires_trial', scenario=case, claimed_meaning=meaning, native_visual_status='not_run_current_task')
    elif name in quantity_constants:
        case, meaning = quantity_constants[name]
        record.update(disposition='named_quantity_policy_requires_trial', scenario=case, claimed_meaning=meaning, value=row.get('value'), expression=row.get('expression'), native_visual_status='not_run_current_task')
    elif name.startswith(('Unknown','unknown','Field')):
        record.update(disposition='excluded_unresolved_numeric_name', reason='Numeric/unknown spelling has no claimed gameplay intent; bytes stay retained.')
    elif file in nonvisual:
        record.update(disposition='nonvisual_transport_trace_codec_or_metrics', reason='Framing, transport capacity, trace/provenance/metrics or generic schema representation. No independent visible game-effect name is claimed.')
    elif file in equipment or file in {'v2/internal/bap/selected_reference.go','v2/internal/bap/projector.go'}:
        record.update(disposition='transferred_equipment', reviewer='visual_semantics_equipment', reason='Item/talent/quest descriptor, inventory projection or persisted investment state; physical pickup/source effects remain actor-owned.')
    elif file.startswith('v2/internal/debugapi/'):
        if owner in {'requestError','debugUint16Param','debugUint32Param','AccountAccess','Server','eventRequest'} or name in {'Dispatcher','Server','AccountAccess','requestError','debugUint16Param','debugUint32Param','eventRequest'}:
            record.update(disposition='nonvisual_account_api_envelope_or_guard', reason='Account-scoped API envelope, numeric parser, ownership check or service dependency. Actual granted item fields belong to equipment; raw packet/event injection is rejected by validateEvent.')
        else:
            record.update(disposition='transferred_equipment', reviewer='visual_semantics_equipment', reason='Sandbox item/quest/unlock request or view alias. Equipment must link actual typed descriptor fields; API request spelling is not separate native proof.')
    elif file in environment:
        record.update(disposition='transferred_environment', reviewer='visual_semantics_environment', reason='World/current/load/authority ownership, entity epoch, room membership or session admission. Actor allocation and generation effects are separately inventoried.')
    elif '.presentation' in owner or 'Objective' in owner and '.literal@' in owner or file in {'v2/internal/bap/awoken.go','v2/internal/bap/a_key_awaits.go','v2/internal/bap/hangar_stakes.go','v2/internal/bap/hero_return.go','v2/internal/bap/speaker.go','v2/internal/bap/the_wakening_av.go','v2/internal/bap/the_dreadnaught_av.go'}:
        record.update(disposition='transferred_presentation', reviewer='visual_semantics_presentation', reason='Cinematic/HUD/navigation/cue presentation binding. Content identity is not independently a new native visual control.')
    elif owner == 'missionStats' or name == 'missionStats':
        record.update(disposition='cross_linked_actual_combat_and_presentation', scenario='combat_terminal', reviewer='visual_semantics_presentation', reason='Persisted kills/precision/deaths/primary derived from typed real combat events; presentation owns displayed statistic vectors, actors owns actual cause.')
    elif name in aliases and row['kind'] == 'struct_field':
        semantic_id, case = aliases[name]
        record.update(disposition='canonical_actor_semantic_alias', semantic_id=semantic_id, scenario=case, reason='Reviewed population/device policy wrapper retains the same quantity/control meaning. Per-content ordinal values are not accepted by alias alone.', native_visual_status='not_run_current_task')
    elif row['kind'] == 'type_definition' or row['kind'] == 'type_alias':
        record.update(disposition='structural_type_or_source_policy', reason='Container/interface/type declaration; fields are independently retained in this per-ID review. The type name alone is not a visible gameplay effect.')
    elif row['kind'] == 'constant':
        if name in {'raidShieldHidden','raidShieldVisible','saberShoreHatchRetractedTarget'}:
            record.update(disposition='contextual_device_target_alias', scenario='f4_channels' if name.startswith('raid') else 'f22_channels', reason='Device-specific target polarity; exact source binding must be observed. No global open/power/visibility interpretation.', native_visual_status='not_run_current_task')
        elif name in {'lootPickupSucceeded','lootPickupRejected'}:
            record.update(disposition='physical_pickup_result_enum', scenario='loot_producer', value=row.get('value'), reason='Named pickup success/rejection response; actual controller pickup plus inventory receipt required.', native_visual_status='not_run_current_task')
        elif name in {'strikeMatchmakingWait','strikeFireteamSize'}:
            record.update(disposition='transferred_presentation', reviewer='visual_semantics_presentation', reason='Identity lane explicitly declined: matchmaking launch/party policy belongs to presentation/matchmaking, separate from character identity.')
        else:
            record.update(disposition='content_identity_or_implementation_bound', reason='Exact authored activity/registry/token/phase/source identity or codec/status/retry bound. Per-content values are retained, without expanding universal field verification into every mission replay.')
    elif owner.startswith(('collectible','Collectible','publicCollectible')):
        record.update(disposition='physical_collectible_alias_or_source_identity', scenario='carry_parent' if 'Actor' in owner else 'loot_producer', reason='Source token, placement, actor identity, claim or allocation wrapper. Physical activation/pickup and parent/identity semantics use the corresponding canonical cases; grant aftermath is equipment-owned.', native_visual_status='not_run_current_task')
    elif owner in {'LootPickupRequest','lootAllocation','lootAllocationDelta','lootPickupResult'}:
        record.update(disposition='physical_loot_request_or_allocation_alias', scenario='loot_producer', reason='Native source/allocation request or result. RawKind/Quantity/item contents cross-link to equipment; independent source binding and actual pickup remain actor-owned.', native_visual_status='not_run_current_task')
    elif owner.startswith(('publicAmbient','publicMonitor','publicMission')):
        record.update(disposition='public_population_source_or_receipt', scenario='public_population_policy', reason='Exact source identity or whole-publication receipt. Named quantity/entry/consumed controls are separately promoted above; receipt identity is not a new visible control.', native_visual_status='not_run_current_task')
    elif owner == 'ControllerSenseRecord':
        record.update(disposition='typed_controller_observation_container', reason='Generic raw controller observation; native meaning belongs to its exact family/schema and separately named typed projections, not generic State/Mode/Flags guesses.')
    elif row['kind'] == 'struct_field' and (name[:1].islower() or '.literal@' in owner or '.func@' in owner):
        record.update(disposition='server_receipt_lifecycle_or_local_binding', reason='Exact retained source/admission/transport/outbox/local wrapper. No independent native meaning is inferred from private storage. Related actor/world/device controls are separately tested.')
    else:
        record.update(disposition='authored_content_binding_or_reconstruction_policy', reason='Exact authored scene/controller/actor/member/placement/interaction identity or mission policy binding. Physical semantics map to canonical allocation/route/filter/interaction cases; individual content IDs remain separately pending.', native_visual_status='not_run_current_task')
    result.append(record)

# Explicit incoming handoffs retain all IDs, including already classified types.
extra_ids = ['sym_66a883c1967cfe2e643d269c','sym_d68f8a6bfd79a842fdec2e65','sym_a26b6773946472a2ce0d95b4','sym_dd02fb42ee457a65553b4b24']
for row in ast.values():
    if row['location']['file'] == 'v2/internal/bap/collectible_awards.go' and row.get('owner') in {'collectibleClaim','collectibleClaimKey'}:
        extra_ids.append(row['id'])
for identity in extra_ids:
    if any(row['ast_id'] == identity for row in result):
        continue
    row = ast[identity]
    result.append(dict(ast_id=row['id'], source=row['location'], kind=row['kind'], owner=row.get('owner',''), name=row['name'], disposition='accepted_incoming_physical_alias', scenario='loot_producer', reason='Explicit equipment/presentation transfer: physical source/claim/trigger staging. Grant contents and audio/HUD remain peer-owned.', native_visual_status='not_run_current_task'))

(HERE/'tail-review.jsonl').write_text(''.join(json.dumps(row,sort_keys=True)+'\n' for row in result))
summary = dict(assigned_ids=len(rows), assigned_classified=len({row['ast_id'] for row in result}&{row['id'] for row in rows}), incoming_transfer_ids=len(result)-len(rows), dispositions=dict(collections.Counter(row['disposition'] for row in result)), sources=source_review, native_acceptance='none')
(HERE/'tail-review-summary.json').write_text(json.dumps(summary,indent=2)+'\n')
print(json.dumps({key:value for key,value in summary.items() if key!='sources'},indent=2))
