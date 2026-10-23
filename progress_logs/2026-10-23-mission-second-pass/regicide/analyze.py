"""Content discriminators and unchanged actual-writer comparison."""
import collections
import gzip
import hashlib
import json
from pathlib import Path

ROOT=Path('/mnt/nas/srv/tmp/d1-mission-second-pass-20261023/assets/regicide')
OLD=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/regicide')
MEDIA=Path('/mnt/nas/srv/tmp/d1-mission-second-pass-20261023/media/regicide')
SOURCE=Path('/tmp/d1-mission-second-pass-20261023/regicide/source')

def read(path):
    return json.loads(path.read_text())

def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()

def write(name,value):
    (ROOT/name).write_text(json.dumps(value,indent=2)+'\n')

census=read(OLD/'complete-family-census.json')
population=read(OLD/'population-spatial-inventory.json')
assert census['families']['40']==5 and census['families']['6']==1
assert census['families']['1']==395 and census['families']['2']==35
assert population['population_controllers']==430
write('source-population-discriminator.json',{
    'source_census_sha256':sha(OLD/'complete-family-census.json'),
    'source_census':{k:v for k,v in census.items() if k!='definitions'},
    'population_inventory_sha256':sha(OLD/'population-spatial-inventory.json'),
    'categories':population['categories'],
    'guide_sources':['https://primagames.com/news/destiny-taken-king-regicide-story-mission',
                     'https://www.destinypedia.com/Regicide/Walkthrough'],
    'observations':['Both rechecked guides describe sequential henchman entrances; the wiki offers an approximate60% threshold.',
                    'Dense Normal34 Rhino context shows Ta\u2019aun taking damage while alive before Baxx appears around339s.',
                    'Guide mist threshold differs (roughly quarter versus20%); neither establishes a native quantized value or task producer.',
                    'Source alternatives and later Oryx stages remain scoped and unactivated without an earned callback.'],
    'decision':'Retain staged Baxx positive body<=9/15 or earned death, current music-only Oryx body<=4/15, and existing mandatory/optional populations.',
    'limits':['Health anchors are guide-backed approximations, not decoded native constants.',
              'Visibility, allocation, consumed quota and independent kill terminals are not interchangeable.',
              'No exact retail Regicide authority capture or installed-platform equality for recordings is qualified.']})

native=read(ROOT/'native-window.json')
assert native['counts']['C06_packets']==1901 and native['counts']['S05_packets']==1402
assert not native['decode_errors']
f40=[r for r in native['rows'] if r.get('sensor',{}).get('variant')==40]
f6=[r for r in native['rows'] if r.get('sensor',{}).get('variant')==6]
assert len(f40)==2 and all(r['bits']==2 for r in f40)
assert native['counts'].get('C06_family40',0)==0 and len(f6)==4
performance=read(OLD/'performance-cinematic-audit.json')
machines=[]
for row in performance['performance_controllers']:
    machine={k:v for k,v in row.items() if k!='source_ai'}
    machine['source_ai']=[{k:v for k,v in ai.items() if k!='interface_contract'} |
                          {'performance_categories':ai['interface_contract']['performance_categories'],
                           'sequences':ai['interface_contract']['sequences']} for ai in row['source_ai']]
    machines.append(machine)
write('native-performance-discriminator.json',{
    'capture_scope':native['scope'],'capture_sha256':native['source_sha256'],
    'complete_decoded_packet_counts':native['counts'],'decode_error_count':0,
    'F40_authority':f40,'F6_authority':f6,
    'source_performance_controllers':machines,
    'accepted_current_server_correction':'native-presentation-correction.json',
    'decision':'No F40 task or acknowledgement-derived death gate can be recovered from this window. Immediate F6 is not evidence of a missing visible death presentation.',
    'limits':['This is accepted custom-server input/output, not retail mission policy.',
              'Both F40 records have absent state; no authored task/state/generation vector is emitted.',
              'Available AI category action hashes do not identify the death task or server callback.',
              'F6 owns an admitted occurrence; exact death asset ownership remains unproven.']})

raw=read(ROOT/'raw-private-f5-prerequisites.json')
taunts=[r for r in raw['controllers'] if r['key'] in ('a8d24bcb:5:22','a8d24bcb:5:25')]
assert len(taunts)==2 and all(r['mode']==0 and not r['prerequisites'] for r in taunts)
write('voice-film-discriminator.json',{
    'narrative_raw_F5_count':len(raw['controllers']), 'total_scoped_F5_identities':74,
    'missing_taunt_configs':taunts,
    'decision':'No new taunt, death sequence or film-audio producer.',
    'limits':['Mode0 finite cues22/25 have no serialized prerequisite yielding a safe earned callback.',
              'Supported audio identity does not recover random/performance admission.',
              'The accepted native death/title observation narrows an omission claim without assigning audio ownership.',
              'Retain film-owned audio and existing unresolved source-positive cue37; its weak/null candidates do not justify a new producer.']})

music=read(OLD/'f11-policy-evidence.json')
config=read(OLD/'f11-config.json')
assert len(config['parameters'])==1 and len(config['parameters'][0]['choices'])==19
assert config['source_active_flags']['value']==524287
write('music-discriminator.json',{
    'source_config_sha256':config['config_sha256'],'declared_arity':1,
    'choice_count':19,'active_state_flags':config['source_active_flags'],
    'same_descriptor':'81271d04','bank_sha256':music['bank_sha256'],
    'secondary':music['secondary'],
    'decision':'Retain complete one-word selections and explicit[0] at movie handoff. Native secondary owns45000ms Stop; no added server timer or ending bit.',
    'limits':['F11 has no playback clock and remains ungraded by the F5 scorer.',
              'Recorded death/title/Eris clocks are not mapped onto server delays or State callbacks.']})

before=read(OLD/'final-verified/runtime.json')
after=read(ROOT/'current-writer/runtime.json')
assert before==after
write('final-runtime.json',after)
music_path=[]
for row in after['music_emissions_ungraded']:
    if not music_path or music_path[-1]!=row['arguments']:
        music_path.append(row['arguments'])
assert music_path==[[1],[4],[64],[256],[512],[8192],[65536],[0]]
before_feedback=read(OLD/'final-verified-feedback.json')
after_feedback=read(ROOT/'after-frozen-audio-feedback.json')
assert before_feedback['controller_output_counts']==after_feedback['controller_output_counts']
write('frozen-writer-audio-comparison.json',{
    'previous_runtime_sha256':sha(OLD/'final-verified/runtime.json'),
    'current_runtime_sha256':sha(ROOT/'current-writer/runtime.json'),'complete_runtime_equal':True,
    'F5_observations_including_stops':len(after['presentation_emissions']),
    'active_F5_keys':sorted({r['controller_key'] for r in after['presentation_emissions'] if r['marker']!=255}),
    'F11_observations':len(after['music_emissions_ungraded']),'F11_distinct_trajectory':music_path,
    'gameplay_checks':after['gameplay_checks'],
    'ledger_sha256':sha(OLD/'audio-ledger.json'),'coverage_sha256':sha(OLD/'trusted-coverage.json'),
    'audio_identity_counts':after_feedback['audio_identity_counts'],
    'controller_outputs_before':before_feedback['controller_output_counts'],
    'controller_outputs_after':after_feedback['controller_output_counts'],
    'limits':after['limits']})
write('before-frozen-audio-feedback.json',before_feedback)
controls=read(OLD/'final-controls-validation.json')
restored=controls[-1]['restored_source_hashes']
write('reused-controls.json',{
    'prior_control_receipt_sha256':sha(OLD/'final-controls-validation.json'),
    'controls':controls,
    'current_target_pins':{name:{'sha256':sha(SOURCE/name),'same_as_prior_restored_target':sha(SOURCE/name)==pin}
                           for name,pin in restored.items()},
    'limit':'Historical independently failing controls preserved; no new production improvement or repeated mutation run claimed.'})

events=[json.loads(l) for l in (ROOT/'focused-test.jsonl').read_text().splitlines() if l.startswith('{')]
passed=[e for e in events if e.get('Action')=='pass' and e.get('Test')]
assert len(passed)==78 and not any(e.get('Action')=='fail' for e in events)
write('focused-summary.json',{'passed_cases':len(passed),'passed_top_level':sum('/' not in e['Test'] for e in passed),
      'failed_events':0,'tests':[{'package':e['Package'],'test':e['Test']} for e in passed]})
contexts=read(MEDIA/'viewing-contact-manifest.json')
for row in contexts:
    row['all_contact_frames_inspected']=True
    row['all_contact_sheets_inspected']=True
write('viewing-coverage.json',{'contexts':contexts,'new_inspected_frames':sum(len(r['frames']) for r in contexts),
      'recording_qualification':{'Rhino':'Actual Normal34 Director; full route, Oryx/mist/retry, victory and most Eris film. Installed PS3 1.24 equality unestablished.',
                                 'Marcanine':'Actual Easy34; later2024 upload, full Eris/Results. Not ordinary Normal34 count evidence.',
                                 'Smoke':'Normal34; prior context retained; cut near890 skips initial Oryx, ends before Eris.'},
      'observations':{'rhino-death':'Black/loading1444-1449; letterboxed Oryx presentation1450-1494, title1500-1510, Eris scene1516. Appearance alone does not establish F6 resource ownership.',
                      'easy-death':'Last visible combat1250-1252; dark1253-1257; Oryx presentation1258-1303, title1309-1320, Eris1326. Independent difficulty supports presentation order, not ordinary combat policy.',
                      'rhino-baxx':'Ta\u2019aun visibly alive and damaged during306-338; Baxx first visible around339 while Ta\u2019aun remains. HUD does not supply an exact15-bin native threshold.'},
      'limits':['Every listed contact frame inspected; not every source frame watched.',
                'All full recordings/audio/fingerprints reused in place. No whole video download or fingerprint run.',
                'Video clocks, original custom-server timestamps and virtual driver time remain separate.']})

for name in ['native-window.json','focused-test.jsonl','native-export-test.jsonl',
             'after-frozen-audio-feedback.json','before-frozen-audio-feedback.json',
             'focused-export-input-path-setup-failure.jsonl']:
    (ROOT/(name+'.gz')).write_bytes(gzip.compress((ROOT/name).read_bytes(),mtime=0))
print(json.dumps({'tests':78,'runtime_equal':True,'frames':246,
                  'audio':after_feedback['controller_output_counts'],'music_path':music_path}))
