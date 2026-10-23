import collections,gzip,hashlib,json
from pathlib import Path
r=Path('/mnt/nas/srv/tmp/d1-mission-second-pass-20261023/assets/last-array');old=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/last-array');capture=old/'capture-source/corrected/decrypted_bap.jsonl';sha=lambda b:hashlib.sha256(b).hexdigest()
blob=capture.read_bytes();assert sha(blob)=='b765d8e7d40af5b03039808da617b5117d952712ee64072533152b86b7727b4b'
metadata={};connection=-1
for line in blob.splitlines():
 x=json.loads(line)
 if x.get('kind')=='bap_connection':connection+=1
 elif x.get('kind')=='bap_frame' and x.get('payload_hex'):
  key=(x['frame_order'],x.get('context',0),sha(bytes.fromhex(x['payload_hex'])));metadata[key]={'conn_index':connection,'timestamp_seconds':x['frame_ts'],'frame_index':x['frame_index']}
rows=json.load(open(r/'original-context.json'))
for x in rows:x.update(metadata[(x['frame'],x['context'],x['payload_sha256'])])
rows.sort(key=lambda x:(x['frame'],x['conn_index']))
(r/'original-context.json.gz').write_bytes(gzip.compress((json.dumps(rows,indent=2)+'\n').encode(),mtime=0))
actors=collections.defaultdict(list);f1=collections.defaultdict(list);authority=collections.Counter();family_rows=collections.defaultdict(list);sequences=collections.defaultdict(list);consumed=[]
for x in rows:
 if x.get('direction')=='input':
  for z in x.get('records',[]):
   k=z['record']['sensor'];s=z.get('squad_state',{})
   if k['key']==0x85639457 and k['variant']==1 and s.get('ConsumedByTemplate') is not None:consumed.append({'frame':x['frame'],'sensor':k,'state':s})
  continue
 for z in x.get('records',[]):
  k=z['sensor'];ident=f'{k["key"]:08x}:{k["variant"]}:{k["index"]}';authority[(f'{k["key"]:08x}',k['variant'])]+=1
  if k['key']==0x85639457:
   family_rows[k['variant']].append({'frame':x['frame'],'index':k['index'],'bits':z['bits'],'conn_index':x['conn_index']})
   if k['variant']==2 and z.get('enabled'):actors[k['index']].append({'frame':x['frame'],'conn_index':x['conn_index'],'raw_hex':z['raw_hex'],'bits':z['bits']})
   if k['variant']==1 and any(n>0 for n in (z.get('desired_counts')or[])):f1[k['index']].append({'frame':x['frame'],'conn_index':x['conn_index'],'counts':z['desired_counts']})
  if k['key']==0xf9e600a7 and k['variant']==5 and z.get('sequence_state'):
   seq={'frame':x['frame'],'conn_index':x['conn_index'],'header':x['header'],'timestamp_seconds':x['timestamp_seconds'],**z['sequence_state']}
   sequences[k['index']].append(seq)
assert set(actors)=={14,33,35,37,60,62,64,66} and len(f1)==22
assert {row['conn_index'] for values in actors.values() for row in values}=={6}
unique={i:sorted({tuple(row['counts']) for row in values}) for i,values in f1.items()}
summary={'capture_sha256':sha(blob),'scan':'Complete corrected July26 file to EOF, no frame-order early break. Connection headers independently rejoined to decoded frame/payload hashes.','rows':len(rows),'frame_bounds':[min(x['frame'] for x in rows),max(x['frame'] for x in rows)],'output_connection_counts':dict(collections.Counter(x['conn_index'] for x in rows if x.get('direction')=='output')),'private_positive_actor_indices':sorted(actors),'positive_ground_actors':[14,33,35,37],'positive_ordered_transports':[60,62,64,66],'actor16_enabled':False,'private_positive_actors':dict(actors),'private_positive_f1':dict(f1),'private_positive_f1_identities':len(f1),'distinct_positive_f1_vectors':sum(len(x) for x in unique.values()),'distinct_vectors_by_index':unique,'private_consumed_template_reports':len(consumed),'private_positive_consumed_template_reports':sum(any(n>0 for n in z['state']['ConsumedByTemplate']) for z in consumed),'private_consumed_template_timeline':consumed,'authority_family_counts':[{'registry':k[0],'family':k[1],'records':v} for k,v in sorted(authority.items())],'scoped_f6_f11_f40_record_count':sum(v for (reg,fam),v in authority.items() if fam in [6,11,40]),'limits':['22 first-positive group vectors are implemented; three additional cumulative pressure vectors[4,4]/[6,6]/[8,8] remain unreconstructed.','Four positive transports are evidence, not bare-enable instructions; ordered F56 route/task references occur inside their actor command vectors.','A zero parent desired quota does not suppress an independently enabled fixed actor.','The prior absence claim was false: positive field10 quota reports exist. Serving-generation probes remain explicit stimuli rather than an original replay; consumed quota is not kill credit.']}
(r/'full-authority-census.json').write_text(json.dumps(summary,indent=2)+'\n')
seq19=[];last=None
for x in sequences[19]:
 v=(x['StartTick'],x['Marker'],str(x['Arguments']))
 if v!=last:seq19.append(x);last=v
active=next(x for x in seq19 if x['frame']==19920);stop=next(x for x in seq19 if x['frame']==19927)
assert active['Arguments']==stop['Arguments']==[63] and active['Marker']==0 and stop['Marker']==255 and stop['StartTick']==-1
fixture=json.load(open('/tmp/d1-mission-second-pass-20261023/last-array/source/v2/internal/bap/testdata/retail-presentation/last-array-av-runtime.json'))['segments'][0]
return_input=next(x for x in fixture['original_inputs'] if x['frame_order']==19979 and x['kind']==18)
assert stop['frame']<return_input['frame_order']
ends={'music19_changes':seq19,'selected_end':{'active63':active,'explicit_stop63':stop,'separation_header_ticks':stop['header']['Sequence']-active['header']['Sequence'],'return_approach_frame':return_input['frame_order'],'return_approach_timestamp_us':return_input['timestamp_us'],'return_approach_sha256':return_input['inner_sha256']},'speech_changes':{},'best_effort_policy':'Use existing earned defenseComplete as the stop boundary, preserving active63 in the preceding outbox command. Do not fit the original observed interval or move the completion/return gate.','native_tail':'music-stop-native-contract.json','transport_negative':'Actor62 remains positively enabled through20018, beyond explicit music stop19927; transport Enabled alone does not gate the ending.','remaining_speech_limit':'Native mode1 VO11 is volume-gated, not F5:10 completion-gated. Its original18698 activation follows10. Modes0 VO13/14/15 have no prerequisites; no coarm/FIFO/timer introduced.'}
for i in [10,11,13,14,15,16,17]:
 changes=[];last=None
 for x in sequences[i]:
  v=(x['StartTick'],x['Marker'])
  if v!=last and x['Marker']!=255:changes.append(x)
  last=v
 ends['speech_changes'][i]=changes
(r/'music-speech-discriminators.json').write_text(json.dumps(ends,indent=2)+'\n')
pressure={'key':'85639457:1:38','name':'sq_hive_assault_thrall[0]','demands':f1[38],'distinct_vectors':unique[38],'consumed_reports_in_complete_source':[z for z in consumed if z['sensor']['index']==38],'decision':'Keep only the first finite2,2 occurrence. Reject an arbitrary four-refill budget or quota-as-kills interpretation.','missing_discriminator':'Original consumption/refill task callback and independently authored finite repeat/retirement rule. The observed last cumulative8,8 does not establish an exhaustion budget.'}
(r/'pressure-refill-discriminator.json').write_text(json.dumps(pressure,indent=2)+'\n')
# Keep the compact frozen actual outputs from intake available for before/after.
log=r/'census-focused-tests.jsonl';go=[json.loads(x) for x in log.read_text().splitlines() if x.startswith('{')];output=''.join(x.get('Output','') for x in go)
(r/'census-focused-tests.jsonl.gz').write_bytes(gzip.compress(log.read_bytes(),mtime=0))
passes=[x for x in go if x['Action']=='pass' and x.get('Test')]
(r/'intake-summary.json').write_text(json.dumps({'passed_cases':len(passes),'top_level':len([x for x in passes if '/' not in x['Test']]),'failed':[x for x in go if x['Action']=='fail'],'test_log_sha256':sha(log.read_bytes())},indent=2)+'\n')
print(json.dumps({'source_rows':len(rows),'positive_f1_identities':len(f1),'distinct_vectors':sum(len(x) for x in unique.values()),'positive_actors':sorted(actors),'stop_before_return':True,'intake_cases':len(passes)}))
