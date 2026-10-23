"""Reinspect actual output with existing codec; export paired audio feedback."""
from pathlib import Path
import base64,gzip,hashlib,json,subprocess,sys
ROOT=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/last-array')
SOURCE=Path('/tmp/d1-story-av-20261022/last-array/source')
sys.path.insert(0,str(SOURCE/'tools'))
from encounter_workbench import squad_authority
from offline_actor_record import decode_actor_record

def digest(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def runtime_from(path,prefix):
 rows=[json.loads(l)for l in path.read_text().splitlines()if l.startswith('{')]
 text=''.join(r.get('Output','')for r in rows)
 found=[json.loads(line.split(prefix+' ',1)[1])for line in text.splitlines()if prefix+' ' in line]
 assert len(found)==1,(path,prefix,len(found))
 return rows,found[0]
def positives(data):
 retained={};found={}
 for row in data['population_observations']:
  key=row['Key']
  if row['Role']!=1 or key['key']!=0x85639457 or key['variant']!=1:continue
  ident=f'{key["key"]:08x}:1:{key["index"]}'
  record=row['Record']
  state=squad_authority(dict(payload_hex=base64.b64decode(record['Data']).hex(),bits=record['Bits']),retained.get(ident))
  retained[ident]=state
  counts=state.get('counts',[])
  if any(n>0 for n in counts)and counts not in found.get(ident,[]):found.setdefault(ident,[]).append(counts)
 return found
log=ROOT/'final-focused-v5.jsonl'
rows,after=runtime_from(log,'LAST_ARRAY_AV_PRIVATE_FLOW')
_,before=runtime_from(ROOT/'prior-producer-runtime.jsonl','LAST_ARRAY_AV_PRIOR_FLOW')
expected=json.loads((SOURCE/'v2/internal/bap/testdata/last-array-av-source.json').read_text())['groups']
summary={}
for label,data,path in [('before',before,ROOT/'prior-producer-runtime.jsonl'),('after',after,log)]:
 actual=positives(data)
 exact=sum(row['desired']in actual.get(f'85639457:1:{row["index"]}',[])for row in expected)
 fixed=set()
 for row in data['population_observations']:
  key=row['Key'];record=row['Record']
  if key['key']==0x85639457 and key['variant']==2 and record['Bits']>2:
   decoded=decode_actor_record(dict(payload_hex=base64.b64decode(record['Data']).hex(),bits=record['Bits']))
   if decoded.get('authority',{}).get('enabled'):fixed.add(key['index'])
 emissions=[]
 for row in data['observations']:
  key=row['Key'];state=row['State']
  emissions.append(dict(controller_key=f'{key["key"]:08x}:{key["variant"]}:{key["index"]}',marker=state['Marker'],arguments=state['Arguments'],time_us=row['At']//1000,source='actual_selected_writer',refresh=row['Refresh'],header_sequence=row['Header'],start_tick=state['StartTick']))
 runtime=dict(runtime_kind='offline_registered_private_actual_selected_writers',presentation_emissions=emissions,source_log_sha256=digest(path),limits=['Declared earned private admission; not a full mission native replay.','Consumed-template probes acknowledge actual current allocations; original July26 has no field10.','No server time fitted from recording/file-zero; native music predicates and bank transition roles remain independently qualified.'])
 artifact_label='before'if label=='before'else'after-f2'
 out=ROOT/(artifact_label+'-runtime.json');out.write_text(json.dumps(runtime,indent=2)+'\n')
 summary[label]=dict(unique_positive_private_groups=len(actual),enabled_private_actor_indices=sorted(fixed),exact_captured_positive_vectors=exact,positive_demands=actual,music_masks=[e['arguments']for e in emissions if e['controller_key']=='f9e600a7:5:19' and e['marker']==0 and not e['refresh']],f5_records=len(emissions),runtime_sha256=digest(out))
 (ROOT/(artifact_label+'-actual-output.json.gz')).write_bytes(gzip.compress((json.dumps(data,indent=2)+'\n').encode(),mtime=0))
coverage=ROOT/'trusted-audio-coverage.json'
coverage.write_text(json.dumps(['f9e600a7:5:19'],indent=2)+'\n')
commands=[]
for label in ['before','after']:
 artifact_label='before'if label=='before'else'after-f2'
 command=['python3',str(SOURCE/'tools/encounter_audio_evidence.py'),'evaluate','--ledger',str(ROOT/'audio-ledger-reviewed.json.gz'),'--candidate',str(ROOT/(artifact_label+'-runtime.json')),'--coverage',str(coverage),'--out',str(ROOT/(artifact_label+'-audio-feedback.json.gz'))]
 out=ROOT/(artifact_label+'-audio-feedback.json.gz')
 reused=out.exists()
 if not reused:
  result=subprocess.run(command,cwd=SOURCE,capture_output=True,text=True)
  assert result.returncode==0,result.stderr
 feedback=json.loads(gzip.decompress(out.read_bytes()))
 expected={digest(ROOT/'audio-ledger-reviewed.json.gz'),digest(ROOT/(artifact_label+'-runtime.json')),digest(coverage)}
 assert expected <= {row['sha256']for row in feedback['provenance']}
 commands.append(dict(command=command,exit_code=0,reused_hash_verified_immutable_output=reused,output_sha256=digest(out)))
 summary[label]['audio_counts']=feedback['controller_output_counts']
summary['audio_limits']='Same frozen967observation ledger/8supported waveform identities; only actual common music controller19 is trusted coverage. Media/action/native predicate ambiguity is not audible success credit. Launch VO version mismatch stays unresolved.'
summary['final_validation']=dict(passed_tests=[r['Test']for r in rows if r.get('Action')=='pass'and r.get('Test')],failed_tests=[r.get('Test')for r in rows if r.get('Action')=='fail'],source_log_sha256=digest(log),checks={k:after[k]for k in ['captured_positive_vectors_checked','award_receipt_found','results_delivered']})
summary['commands']=commands
(ROOT/'runtime-comparison-final.json').write_text(json.dumps(summary,indent=2)+'\n')
print(json.dumps({label:{k:v for k,v in summary[label].items()if k not in ['positive_demands']}for label in ['before','after']}))
