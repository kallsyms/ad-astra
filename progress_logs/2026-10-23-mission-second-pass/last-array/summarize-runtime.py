import base64,collections,gzip,hashlib,json,subprocess,sys
from pathlib import Path
r=Path('/mnt/nas/srv/tmp/d1-mission-second-pass-20261023/assets/last-array');s=Path('/tmp/d1-mission-second-pass-20261023/last-array/source');old=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/last-array');sys.path.insert(0,str(s/'tools'))
from encounter_workbench import squad_authority
from offline_actor_record import decode_actor_record
sha=lambda b:hashlib.sha256(b).hexdigest()
def parse(name):
 p=r/name;rows=[json.loads(l) for l in p.read_text().splitlines() if l.startswith('{')];out=''.join(x.get('Output','') for x in rows);return rows,out
summaries={};flows={}
for label,name in [('before','census-focused-tests.jsonl'),('after','final-focused-tests-v2.jsonl')]:
 rows,out=parse(name);flows[label]=[json.loads(x.split('LAST_ARRAY_AV_PRIVATE_FLOW ',1)[1]) for x in out.splitlines() if 'LAST_ARRAY_AV_PRIVATE_FLOW ' in x];assert len(flows[label])==1;data=flows[label][0]
 emissions=[]
 for z in data['observations']:
  k=z['Key'];a=z['State'];emissions.append({'controller_key':f'{k["key"]:08x}:{k["variant"]}:{k["index"]}','marker':a['Marker'],'arguments':a['Arguments'],'time_us':z['At']//1000,'source':'actual_selected_writer','refresh':z['Refresh'],'header_sequence':z['Header'],'start_tick':a['StartTick']})
 runtime={'runtime_kind':'offline_registered_private_actual_selected_writers','presentation_emissions':emissions,'source_log_sha256':sha((r/name).read_bytes()),'limits':['Declared earned private admission; canonical serving generation/challenge probes, not a full original native replay.','Positive original consumed-template feedback exists; sparse original records are distinct from these serving probes.','Native bank owns40s Stop tail and500ms volume transition; no server timer or audible timing score.']}
 (r/(label+'-runtime.json')).write_text(json.dumps(runtime,indent=2)+'\n');(r/(label+'-actual-writer.json.gz')).write_bytes(gzip.compress((json.dumps(data,indent=2)+'\n').encode(),mtime=0))
 retained={};positive=collections.defaultdict(list);actors=set()
 for row in data['population_observations']:
  k=row['Key'];record=row['Record']
  if k['key']!=0x85639457:continue
  ident=f'{k["key"]:08x}:{k["variant"]}:{k["index"]}'
  if k['variant']==1:
   state=squad_authority({'payload_hex':base64.b64decode(record['Data']).hex(),'bits':record['Bits']},retained.get(ident));retained[ident]=state;counts=state.get('counts',[])
   if any(n>0 for n in counts) and counts not in positive[ident]:positive[ident].append(counts)
  elif k['variant']==2 and record['Bits']>2:
   state=decode_actor_record({'payload_hex':base64.b64decode(record['Data']).hex(),'bits':record['Bits']})
   if state.get('authority',{}).get('enabled'):actors.add(k['index'])
 expected=json.load(open(s/'v2/internal/bap/testdata/last-array-av-source.json'))['groups'];exact=sum(x['desired'] in positive.get(f'85639457:1:{x["index"]}',[]) for x in expected)
 assert exact==22 and actors=={14,33,35,37}
 passes=[x for x in rows if x['Action']=='pass' and x.get('Test')];failed=[x for x in rows if x['Action']=='fail'];assert not failed
 summaries[label]={'test_log':name,'test_log_sha256':sha((r/name).read_bytes()),'passed_cases':len(passes),'passed_top_level':len([x for x in passes if '/' not in x['Test']]),'failed':failed,'positive_group_identities':len([v for v in positive.values() if v]),'exact_first_positive_vectors':exact,'ground_actor_indices':sorted(actors),'f5_records':len(emissions),'music19_nonrefresh':[x for x in emissions if x['controller_key']=='f9e600a7:5:19' and not x['refresh']],'award_receipt_found':data['award_receipt_found'],'results_delivered':data['results_delivered'],'package_results':[x for x in rows if x['Action']=='pass' and not x.get('Test')]}
 cmd=['python3','tools/encounter_audio_evidence.py','evaluate','--ledger',str(old/'audio-ledger-reviewed.json.gz'),'--candidate',str(r/(label+'-runtime.json')),'--coverage',str(old/'trusted-audio-coverage.json'),'--out',str(r/(label+'-frozen-audio-feedback.json.gz'))]
 dest=r/(label+'-frozen-audio-feedback.json.gz')
 if not dest.exists():result=subprocess.run(cmd,cwd=s,capture_output=True,text=True);assert result.returncode==0,result.stderr
 feedback=json.loads(gzip.decompress(dest.read_bytes()));summaries[label]['audio_controller_counts']=feedback['controller_output_counts']
 rows,out=parse(name)
 if label=='after':
  endings=[json.loads(x.split('LAST_ARRAY_SECOND_PASS_MUSIC_END ',1)[1]) for x in out.splitlines() if 'LAST_ARRAY_SECOND_PASS_MUSIC_END ' in x];assert len(endings)==2 and {x['failed_writer_retry'] for x in endings}=={False,True};(r/'music-end-actual-writers.json.gz').write_bytes(gzip.compress((json.dumps(endings,indent=2)+'\n').encode(),mtime=0))
 for p in [r/name]: (r/(p.name+'.gz')).write_bytes(gzip.compress(p.read_bytes(),mtime=0))
assert summaries['before']['audio_controller_counts']==summaries['after']['audio_controller_counts']
(r/'runtime-comparison.json').write_text(json.dumps({'scope':'Same intake/final registered private flow; new stop cases exported separately.','comparison':summaries,'audio_credit':'No audible improvement/timing score; same frozen967observations and trusted music19 coverage.','capture_scope':'22 first-positive group vectors; three further cumulative pressure vectors remain unreconstructed.8positive actors include4unsupported ordered transports.','new_control':'Original19920active63→19927stop is asserted before any finish approach in both new actual writer cases.'},indent=2)+'\n')
for name in ['music-end-candidate-v1.jsonl','music-end-candidate-v2.jsonl','final-focused-tests.jsonl']:
 p=r/name
 if p.exists():(r/(name+'.gz')).write_bytes(gzip.compress(p.read_bytes(),mtime=0))
print(json.dumps({k:{x:v for x,v in d.items() if x in ['passed_cases','passed_top_level','positive_group_identities','exact_first_positive_vectors','ground_actor_indices','f5_records','audio_controller_counts']} for k,d in summaries.items()}))
