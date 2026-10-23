"""Bounded content discrimination; does not edit source or prior evidence."""
import collections
import gzip
import hashlib
import json
from pathlib import Path

ROOT = Path('/mnt/nas/srv/tmp/d1-mission-second-pass-20261023/assets/siege-warmind')
OLD = Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/siege-warmind')
MEDIA = Path('/mnt/nas/srv/tmp/d1-mission-second-pass-20261023/media/siege-warmind')
SOURCE = Path('/tmp/d1-mission-second-pass-20261023/siege-warmind/source')

def read(path):
    return json.loads(gzip.open(path, 'rt').read() if path.suffix == '.gz' else path.read_text())

def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()

def write(name, value):
    (ROOT/name).write_text(json.dumps(value, indent=2)+'\n')

catalog = read(OLD/'source-catalog.json')
full = read(OLD/'full-family-inventory.json.gz')
review = read(OLD/'mission-source-review.json')
slots = [row for obj in catalog['objects'] for row in obj['slots']]
family = collections.Counter(row['variant'] for row in slots)
assert {str(k):v for k,v in family.items()} == catalog['summary']['families']
triggers = [row for row in full['controllers'] if row['variant'] in (28,29)]
exact = [row for row in triggers if 'ef78ad7a:58:27' in json.dumps(row)]
assert not exact
surface = [dict(tag=tag['tag'], sha256=tag['sha256'], volume=row)
           for tag in review['volumes'] for row in tag['volumes']
           if row['key'] == 'ef78ad7a:58:27']
assert len(surface) == 1
private_triggers = [row for row in triggers if row['variant']==29 and
                    row['key'] in ('ef78ad7a','a303830e')]
private_triggers = list({(row['key'],row['index']):row for row in private_triggers}.values())
write('surface-trigger-discriminator.json', {
    'scope':'Resolved installed scenario80cb8101 closure; declaration aliases remain distinct.',
    'catalog_sha256':sha(OLD/'source-catalog.json'),
    'family_declaration_counts':dict(sorted(family.items())),
    'F29_declarations':family[29],
    'F29_distinct_identities':len({(r['key'],r['index']) for r in slots if r['variant']==29}),
    'F29_resolved_placement_rows':sum(r['variant']==29 for r in full['controllers']),
    'F28_declarations':family[28],
    'F28_resolved_placement_rows':sum(r['variant']==28 for r in full['controllers']),
    'surface_volume':surface[0],
    'exact_F28_or_F29_surface_volume_joins':exact,
    'private_resolved_F29':private_triggers,
    'decoded_player_report':{
        'path':'v2/internal/bap/player_sensor_state.go',
        'sha256':sha(SOURCE/'v2/internal/bap/player_sensor_state.go'),
        'has_qualified_decoded_position':False},
    'negative_controls':['a303830e:58:27 is the final-console volume, a different registry from ef78ad7a:58:27.',
                         'Fresh arrival predates the local volume; native mode2 retains activation age.',
                         'Shore load follows the surface line in the continuous D context.'],
    'decision':'Retain cue4 gap; no qualified earned report for this exact local volume.'})

groups = read(OLD/'group-inventory.json.gz')['groups_and_actors']
private = {(r['controller']['key'],r['controller']['variant'],r['controller']['index']):r
           for r in groups if r['controller']['key'] in ('a303830e','bc9a36c7','698062d6','60aa1f18')}
counts = {str(v):dict(collections.Counter(r['classification'] for key,r in private.items() if key[1]==v))
          for v in (1,2)}
assert counts == {'1':{'used':55,'unresolved':24},'2':{'used':3,'unresolved':67}}
write('population-discriminator.json', {
    'group_inventory_sha256':sha(OLD/'group-inventory.json.gz'),
    'distinct_private_identities':len(private), 'classification_counts':counts,
    'used_F1_detail':{'finite_dynamic':52,'zero_demand_fixed_actor_parent':3},
    'unresolved_F1_detail':{'alternate_portal':12,'additional_ogre_support':10,'enforcer':2},
    'guide_sources':[
        'https://primagames.com/eguides/destiny-signature-series-strategy-guide/expansion-i-dark-below/missions/siege-of-the-warmind',
        'https://www.gamerguides.com/destiny/guide/dlc-the-dark-below/missions/siege-of-the-warmind',
        'https://www.cheatcc.com/guides/destiny-guide-walkthrough/expansion-i-the-dark-below-26/story-02-siege-of-the-warmind/'],
    'observations':['Independent level25 E shows damage to Omnigul, retreat, Watcher encounters, later Might and automatic completion.',
                    'Guides differ in wave grouping; a rough ten-second narrative is not a native timer contract.',
                    'Three waves and increasing portal use support existing order without identifying exact alternate source rows.'],
    'decision':'No changed cohort count, refill budget, terminal rule or timer.',
    'limits':['No original ordinary206 retail authority capture qualified.',
              'Quota completion, actor allocation/availability, visible enemies and personal kills are distinct.',
              'E is release-era2014, not an exact PS3 1.24 acoustic/population oracle; B/D are hard-mode contexts.']})

bundle = read(OLD/'audio-bundle-verified-v2.json')
reference = next(x for x in bundle['references'] if x['reference']=='368311924.wav')
matches = {}
for letter in 'abd':
    match = read(OLD/f'audio-matches-{letter}.json')
    matches[letter] = next(x for x in match['references'] if x['reference']==reference['reference'])
write('light-event-discriminator.json', {
    'reference':reference,
    'existing_matches':matches,
    'bank_event_path':{'bank':'80cc3c9f','primary_event':'db3ac2b1','action':'146cf1d4',
                       'sound':'17df91da','media':'15f3fe74','stream_tag':'80cc3ca0'},
    'new_bounded_device_extraction':'device-source-extraction.json',
    'device_extraction_sha256':sha(ROOT/'device-source-extraction.json'),
    'known_device_join':{'controller':'60aa1f18:4:6','name':'o_core_lights',
                         'config':'80cb9750','template':'80cc0528','group':'dg_core_lights',
                         'position':[-64.41367,-20.36153,-26.58589]},
    'new_context_observations':['D1333.5-1337 shows bright floor lights and the central structure before the late fingerprint support1339.05-1341.95.',
                                'E392.5 shows Might collapsing; white floor lighting is visible from about396, before ending subtitles about412.5.',
                                'B650-674 also shows the lit vault and ending speech, but has sparse cue15 fingerprint support.'],
    'decision':'Retain candidate status and do not publish a second cue15 producer.',
    'limits':['The new generic wrapper/component extraction does not resolve the map device-group callback or downstream sound ownership.',
              'Native dispatch_kind1 remains numeric; it is not relabelled as sequence start/exit.',
              'A late acoustic candidate and visible lights do not establish which source controller owned the sound.',
              'No new whole-mission fingerprinting, acoustic review status promotion or Ghidra session.']})

music = read(OLD/'music-cue1-bounded-verified.json')
cue0 = next(row for row in bundle['controllers'] if row['key']=='ef78ad7a:5:0')
write('music-discriminator.json', {
    'cue1_bank_sha256':music['bank_sha256'],
    'cue1_choice_joins':music['controller_choice_joins'],
    'cue0_source_definitions':cue0['source_definitions'],
    'cue0_parameter_tables':cue0['parameter_tables'],
    'cue0_event_components':cue0['components'],
    'decision':'Retain earned mask7 then31 with one activation clock; stop before ending. Do not globally prearm finite cue0.',
    'limits':['Cue0 choice2 references ef78ad7a:58:25 underground volume; choice1 has a null predicate.',
              'No qualified earned optional-route producer or retail exact mask input is recovered.',
              'Native States, spatial predicates, delays and null branches remain client-owned.']})

events = [json.loads(line) for line in (ROOT/'focused-test.jsonl').read_text().splitlines() if line.startswith('{')]
passed = [row for row in events if row.get('Action')=='pass' and row.get('Test')]
summary = {'passed_cases':len(passed),'passed_top_level':sum('/' not in r['Test'] for r in passed),
           'failed_events':sum(r.get('Action')=='fail' for r in events),
           'tests':[{'package':r['Package'],'test':r['Test']} for r in passed]}
assert summary['passed_cases']==68 and summary['failed_events']==0
write('focused-summary.json',summary)
before = read(OLD/'after-runtime-final.json')
after = read(ROOT/'final-runtime.json')
assert before['presentation_emissions'] == after['presentation_emissions']
state_extra = {k:v for k,v in after['state'].items() if k not in before['state']}
assert state_extra == {'actorAvailability':{},'actorCohortRecoveryRequests':{}}
assert all(after['state'][k] == v for k,v in before['state'].items())
def publication_shape(row):
    return {k:v for k,v in row.items() if k!='Record'} | {'RecordBits':row['Record']['Bits']}
assert [publication_shape(r) for r in before['population_observations']] == [publication_shape(r) for r in after['population_observations']]
write('frozen-runtime-comparison.json', {'previous_accepted_runtime_sha256':sha(OLD/'after-runtime-final.json'),
      'fresh_runtime_sha256':sha(ROOT/'final-runtime.json'), 'presentation_emissions_equal':True,
      'earned_state_equal':True,'new_shared_passive_availability_state':state_extra,
      'population_publication_keys_headers_bit_lengths_equal':True,
      'population_record_bytes_equal':before['population_observations']==after['population_observations'],
      'successful_F5_observation_count':len(after['presentation_emissions']),
      'population_observation_count':len(after['population_observations']),
      'activation_and_stop_order':after['presentation_emissions'],
      'limits':['Generated current-life native-schema probes, not original206 retail input.',
                'Complete population records are retained; bytes differ between independently initialized runs and are not claimed equal.',
                'All synthetic timestamps are zero; no video-time registration or timing parity claim.']})
before_feedback = read(OLD/'after-final-audio-feedback.json.gz')
after_feedback = read(ROOT/'after-frozen-audio-feedback.json')
assert before_feedback['controller_output_counts'] == after_feedback['controller_output_counts']
write('frozen-audio-comparison.json',{'ledger_sha256':sha(OLD/'audio-ledger-reviewed.json.gz'),
      'coverage_sha256':sha(OLD/'trusted-audio-coverage.json'),
      'counts_before':before_feedback['controller_output_counts'],
      'counts_after':after_feedback['controller_output_counts'],
      'identity_counts':after_feedback['audio_identity_counts'],
      'no_change':True,'limits':['Existing candidate decisions remain frozen, including light cue15. No timing/acoustic improvement claimed.']})
(ROOT/'before-frozen-audio-feedback.json').write_text(json.dumps(before_feedback,indent=2)+'\n')

contexts = read(MEDIA/'viewing-contact-manifest.json')+read(MEDIA/'viewing-e-dense.json')
for row in contexts:
    row['all_contact_frames_inspected']=True
    row['all_contact_sheets_inspected']=True
meta=read(MEDIA/'source-e.metadata.json')
write('viewing-coverage.json',{'new_recording':{k:meta.get(k) for k in ('id','title','duration','upload_date','channel','availability')},
    'new_recording_url':'https://www.youtube.com/watch?v=qge_1n9bNIs',
    'contexts':contexts,'inspected_frame_count':sum(len(x['frames']) for x in contexts),
    'observations':{'e':'Level25 Watcher label, one player HUD; arrival32-40 then cut into Bunker48. Omnigul appears149, damaged152-164, gone166; Watcher announced172. Might dies392.5; ending subtitles412.5; completion banner424.5; Tower after428 excluded from mission conclusions.',
                    'a_surface':'Dialogue compilation cuts from arrival34 to snow/Sparrow34.5; surface subtitle through47.5. Not continuous native route timing.',
                    'd_surface':'Inventory374-375, resumes375.5; surface cue subtitle appears about379 while riding through the local canyon, continues395.5. Scene admission alone does not identify exact volume occupancy.',
                    'b_d_endings':'Lit vault and central structure surround ending speech; visible light ownership does not recover audio callback.'},
    'limits':['Every listed contact frame inspected; not every source frame watched.',
              'E platform not established; release-era recording predates installed1.24.',
              'Off-camera enemies, video cuts, co-op B/D difficulty and no original ordinary206 authority limit count/trigger inference.',
              'No audio downloaded/fingerprinted for E; prior A/B/D full audio and matches reused.']})

for name in ['focused-test.jsonl','actual-writer-runtime.json','after-frozen-audio-feedback.json','before-frozen-audio-feedback.json']:
    (ROOT/(name+'.gz')).write_bytes(gzip.compress((ROOT/name).read_bytes(),mtime=0))
print(json.dumps({'family_declarations':len(slots),'F29_distinct':53,'private_F1':79,'private_F2':70,
                  'presentation_equal':True,'frames':sum(len(x['frames']) for x in contexts),'tests':summary['passed_cases']}))
