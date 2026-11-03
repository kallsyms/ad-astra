#!/usr/bin/env python3
"""Record explicit owner-level source review for the coordinator's incoming IDs."""
import json
from collections import Counter
from pathlib import Path

root = Path(__file__).resolve().parent
incoming = root.parent / 'inventory/remaining-actors-review.jsonl'
rows = [json.loads(line) for line in incoming.read_text().splitlines()]
trigger_owners = {
    'aKellRisingTrigger', 'blackGardenTrigger', 'buriedCityTrigger',
    'chamberNightRoute', 'gardensSpireTrigger', 'queensRansomTrigger',
    'risingTideTrigger', 'scourgeTrigger',
}
interaction_owners = {
    'blackGardenInteraction', 'buriedCityInteraction', 'chamberNightCrack',
    'dustPalaceConsole', 'exclusionZoneInteraction', 'gardensSpireInteraction',
    'risingTideInteraction', 'theArchiveInteraction', 'warmindInteraction',
}
fixed_owners = {'buriedCityFixedActor', 'worldsGraveFixedActor'}
scene_binding_owners = {'devilsSceneBinding', 'devilsMeshRetirement', 'dustPalaceBranchObject'}
result = []
for incoming_row in rows:
    declaration = incoming_row['declaration']
    owner, name = declaration['owner'], declaration['name']
    location = declaration['location']
    record = {
        'ast_id': declaration['id'], 'owner': owner, 'name': name,
        'kind': declaration['kind'], 'source': location,
        'incoming_sources': [handoff['source'] for handoff in incoming_row['handoffs']],
        'native_visual_status': 'not_run_current_task',
        'source_review_only': True,
    }
    if declaration['kind'] == 'type_definition':
        classification = 'supporting_container'
        reason = 'Reviewed type declaration groups separately represented child fields; no additional independently variable native parameter.'
    elif owner == 'Config' and name == 'WorldPopulationBudget':
        classification = 'canonical_source_alias'
        reason = 'Application configuration is passed into Server.WorldPopulationBudget and publicWorldState.PopulationBudget; reuse public_population_policy, without accepting it from the name.'
        record['semantic_ids'] = ['go.bap.Server.WorldPopulationBudget', 'go.bap.publicWorldState.PopulationBudget']
        record['scenario'] = 'public_population_policy'
    elif owner in trigger_owners:
        classification = 'content_binding_pending_scope'
        reason = 'Exact mission-table locator selects a family29 authored controller/scene/reporter. This does not create a separate semantic toggle per mission. TriggerInitialState.Enabled/ActivationTick remain unresolved native-consumer work, not accepted or excluded as proven.'
        record['semantic_ids'] = ['go.bap.TriggerInitialState.Enabled', 'go.bap.TriggerInitialState.ActivationTick']
    elif owner in interaction_owners:
        classification = 'content_binding_pending_scope'
        reason = 'Reviewed mission interaction table locates the F4 object/F33 filter, owned recipient role and object token. Cross-link typed filter, player tokens and real Ghost interaction; individual hashed/name/index/map values remain content identifiers.'
        record['semantic_ids'] = ['go.bap.PlayerSensorState.ObjectTokens', 'go.bap.PlayerSensorReferenceFilterPredicate.Player']
        record['scenarios'] = ['interaction_filter', 'filter_player', 'ghost_interaction']
    elif owner in fixed_owners:
        classification = 'content_binding_pending_scope'
        reason = 'Reviewed fixed-member table joins separate F2 allocation, zero-demand F1 parent and exact C12 combatant/member identities. Names/IDs/maps/hashes locate content; selector/attachment route through the existing generic F1 policy, not a new field per actor.'
        record['semantic_ids'] = ['go.bap.ActorSensorState.Enabled', 'go.bap.ActorSensorState.Generation', 'go.bap.missionPopulation.Selector', 'go.bap.missionPopulation.Attachment']
        record['scenarios'] = ['actor_allocation', 'combat_identity', 'squad_routing']
    elif owner in scene_binding_owners:
        classification = 'content_binding_pending_scope'
        reason = 'Reviewed table joins existing scene/squad/console or paired physical object controllers to mission event labels. Wave/name/ID identifies authored content; actual retirement, allocation and channel effects remain child cases. No synthetic retirement proves a kill.'
        record['scenarios'] = ['object_allocation', 'squad_population', 'actor_allocation']
    elif owner == 'devilsInteractionEvidence':
        classification = 'server_bookkeeping'
        reason = 'Temporary aggregation of independently observed owned C12/C06 interaction stages under a scene epoch; these booleans are not published native authority or new gameplay switches.'
    elif owner == 'checkpointObjectLifetime':
        classification = 'supporting_container'
        reason = 'Per-recipient map stores the next F4 generation ceiling during checkpoint reset. Child ObjectInitialState.Generation owns the actual native lifecycle effect; the map itself is not a new visual parameter.'
        record['semantic_ids'] = ['go.bap.ObjectInitialState.Generation']
        record['scenario'] = 'object_allocation'
    elif owner == 'ActivityAdmissionLayout':
        classification = 'structural_capacity_or_locator'
        reason = 'Reviewed for-loop constructs PlayerSlots F12 sensor rows, with zero CharacterKey in unused rows, starting at FirstPlayer. Capacity/ordinal does not itself assert visible player population. Actual CharacterKey/Core/team/membership children retain their own cases.'
        record['semantic_ids'] = ['go.bap.PlayerSensorState.CharacterKey', 'go.bap.PlayerSensorState.Core']
    elif owner == 'dustPalacePolicy':
        if name == 'Music':
            classification = 'transferred'
            record['target'] = 'presentation'
            reason = 'Music is a real policy enable passed to Dust Palace music publication; presentation owns native music enable/disable and its audible effect. This is not a content-ID exclusion.'
        else:
            classification = 'supporting_container_or_content_binding'
            reason = 'Reviewed activity-policy composition supplies catalog/game definition, scene registries/checksum and the child console, encounter, flayer, objective and object tables. Actual child state fields remain canonical; this wrapper adds no independent scalar visual claim.'
    elif owner == 'echoChamberArenaVolumes.literal@7':
        classification = 'content_binding_pending_scope'
        reason = 'ControllerName and VolumeIndex locate paired authored arena player-monitor volumes; actual occupancy/filter causes remain capture_occupancy, not a separate semantic meaning for each content row.'
        record['scenario'] = 'capture_occupancy'
    elif owner in {'PlayerSensorRecord', 'PlayerSensorObservation'}:
        if name == 'Reset':
            classification = 'named_lifecycle_pending_native_consumer'
            reason = 'The authority and sensed-buffer reset bits are independent codec controls. Preserve named reset claims pending exact native cache/lifecycle consequence; do not synthesize sensed state merely to claim visual proof.'
        elif name == 'Sequence':
            classification = 'structural_wire_sequence'
            reason = 'Sensed-buffer sequence tracks freshness independently of authority. Reviewed marshal preserves it; no numeric visible meaning is claimed. Natural native sequence and lifetime are supporting evidence for child player fields.'
        else:
            classification = 'supporting_container'
            reason = 'Optional typed authority/sense/state branch carries the canonical PlayerSensorState children, without an additional independently named visual scalar.'
        record['semantic_ids'] = ['go.bap.PlayerSensorState.Core', 'go.bap.PlayerSensorState.CharacterKey', 'go.bap.PlayerSensorState.Team']
    elif owner == 'StoryValue' and name == 'BoundEntity':
        classification = 'supporting_container'
        reason = 'Optional decoded typed branch for native object attachment-parent feedback. HasParent/ParentCharacterKey retain physical carry-parent cases; pointer presence is not a new carryability flag.'
        record['semantic_ids'] = ['go.bap.ObjectBoundEntitySenseState.HasParent', 'go.bap.ObjectBoundEntitySenseState.ParentCharacterKey']
        record['scenario'] = 'carry_parent'
    elif owner == 'StorySenseRecord':
        classification = 'supporting_container'
        reason = 'Decoded F12 metadata or typed player-state payload; actual Core readiness/content/identity/team leaves are separately owned. Byte-buffer/pointer wrapper adds no distinct visual parameter.'
        record['semantic_ids'] = ['go.bap.PlayerSensorState.Core']
    elif owner in {'Session', 'SessionInfo', 'Server', 'outboundMessage'}:
        classification = 'server_bookkeeping_or_transport'
        reason = 'Reviewed connection, queue, service lease, scene/publication cache, resource lifetime or diagnostic projection field. These coordinate delivery of canonical typed native state; they are not additional client-visible native parameters. ActivityEndpoint is transport addressing, sensorIdle is the empty-publication owner, and Guardian stage booleans are server dispatch receipts.'
    else:
        raise RuntimeError(f'Unreviewed incoming declaration {owner}.{name}')
    record['disposition'] = classification
    record['reason'] = reason
    result.append(record)
assert len(result) == 201 and len({row['ast_id'] for row in result}) == 201
(root / 'incoming-201-review.jsonl').write_text(''.join(json.dumps(row, sort_keys=True) + '\n' for row in result))
summary = {'reviewed': len(result), 'dispositions': dict(Counter(row['disposition'] for row in result)), 'dynamic_acceptance_added': 0, 'limit': 'Alias/content/wrapper review closes ownership only. Two player reset controls and existing F29 semantics still need native-consumer qualification.'}
(root / 'incoming-201-summary.json').write_text(json.dumps(summary, indent=2) + '\n')
print(json.dumps(summary, indent=2))
