"""Compare the three closed original World inputs and actual one-pulse observations."""
import hashlib
import json
from pathlib import Path

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment')
CASE = ROOT / 'evidence/cases/eq-world-weapon-pattern-001'
HELD = ['characters', 'items', 'item_talent_state', 'character_equipment', 'item_visual_state', 'account_currencies']

def main():
    result = {'experiment_id':'eq-world-weapon-pattern-001','canonical':'equipment::sym_d5e36cea6038c1c93e440a7a',
              'native_case_id':'equipment.native.world.primary_weapon_pattern','phases':{},
              'native_schema':'808017fd','native_field_path':'/3/6/6/0/2',
              'source_ids':['sym_d5e36cea6038c1c93e440a7a']}
    bodies = {}
    item_bodies = []
    for phase in ('A','B','A2'):
        case = CASE / phase
        closure = json.loads((case/'closed-state-receipt.json').read_text())
        shot = json.loads((case/'measurement/result.json').read_text())
        before = json.loads((case/'measurement/final-before.json').read_text())
        native = json.loads((case/'native-final/receipt.json').read_text())
        full = [row for row in native['World'] if row['complete_pinned_body']]
        assert full
        unique = {row['body_hex'] for row in full}
        assert len(unique)==1
        bodies[phase] = bytes.fromhex(next(iter(unique)))
        item_bodies.extend(bytes.fromhex(row['body_hex']) for row in native['Marshal_item'])
        assert shot['shot_pulses_submitted']==1 and shot['guest_memory_writes']==0
        assert shot['rounds_consumed']==(3 if phase=='B' else 1)
        assert all(closure['source_tables'][name]==closure['final_tables'][name] for name in HELD)
        weapon = before['weapon_snapshot']['weapons'][0]
        result['phases'][phase] = {
            'received_pattern':before['world_equipment']['pattern'],
            'assembled_pattern':before['assembled_equipment']['pattern'],
            'full_world_frames':[row['frame_order'] for row in full],
            'world_sha256':hashlib.sha256(bodies[phase]).hexdigest(),
            'original_trace_sha256':closure['trace_sha256'],
            'native_owner':before['owner'],'actor_position':before['actor']['position'],
            'aim_angles':before['actor']['angles'],
            'loaded_before':weapon['loaded'],'loaded_after':shot['ammo_final']['loaded'],
            'reserve':weapon['reserve'],'magazine_capacity':weapon['magazine_capacity'],
            'weapon_state_definition':weapon['definition'],'rounds_consumed':shot['rounds_consumed'],
            'delayed_loaded':shot['delayed_loaded'],'video_sha256':shot['video_sha256'],
            'video':'%s/measurement/ordinary-pulse.mp4'%phase,
            'before_original':'%s/measurement/final-pre-shot.png'%phase,
            'after_original':'%s/measurement/post-shot.png'%phase,
            'ordinary_changed_tables':closure['changed_tables'],
            'held_tables':{name:closure['final_tables'][name] for name in HELD}}
    assert bodies['A']==bodies['A2']
    assert all(body==item_bodies[0] for body in item_bodies)
    assert len(bodies['A'])==1616 and len(item_bodies[0])==155
    changed_bits=[]
    for i,(a,b) in enumerate(zip(bodies['A'],bodies['B'])):
        changed_bits.extend(i*8+j for j in range(8) if ((a^b)>>(7-j))&1)
    assert changed_bits==[5209,5210,5212]
    positions=[result['phases'][p]['actor_position'] for p in ('A','B','A2')]
    assert all(p==positions[0] for p in positions)
    result.update(full_A2_world_exactly_restored=True, changed_bits_MSB0=changed_bits,
                  all_received_item_bodies_equal=True, received_item_bytes=len(item_bodies[0]),
                  received_item_sha256=hashlib.sha256(item_bodies[0]).hexdigest(),
                  held_table_names=HELD, source_constructor_journal_is_delivery_proof=False,
                  scope='Only the received World Primary pattern changes. Actual ordinary pulse gives 1/3/1 rounds; native weapon definition, magazine capacity, starting ammo/reserve and HUD icon are downstream pattern-selected covariates, not held inputs.',
                  limits=['No target, damage, element, loot, catalog/public-kind, equip, roster/API alias, rate-of-fire formula or generic pattern-value claim.',
                          'Fresh lifetimes have different activity/owner/generation identities and scene clock/lighting; own source/key and per-lifetime guards are qualified independently.',
                          'Same ordinary right-stick setup and actor position/yaw; small pitch differences are reported, not hidden.',
                          'Runner label says empty floor; originals actually aim at unobstructed empty entry scenery and a stop sign. No enemy is used.',
                          'A audio backend is requested Null in preserved config. The gzip archive under A is actually B by its header; dated correction prevents using it as A effective-backend proof.'])
    with (CASE/'cohort-comparison.json').open('x') as stream:
        json.dump(result,stream,indent=2);stream.write('\n')
    print(json.dumps({'changed_bits':changed_bits,'rounds':[result['phases'][p]['rounds_consumed'] for p in ('A','B','A2')],
                      'full_world_restored':True,'all_item_bodies_held':True}))

if __name__=='__main__':
    main()
