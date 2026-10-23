import base64,collections,gzip,hashlib,json
from pathlib import Path
root=Path('/mnt/nas/srv/tmp/d1-mission-second-pass-20261023/assets/warmind')
old=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/warmind')
log=root/'census-focused-tests.jsonl'
go=[json.loads(x) for x in log.read_text().splitlines() if x.startswith('{')]
output=''.join(x.get('Output','') for x in go)
def marked(marker):
 return [json.loads(x.split(marker+' ',1)[1]) for x in output.splitlines() if marker+' ' in x]
rows=sorted(marked('WARMIND_SECOND_PASS_ROW'),key=lambda x:x['frame'])
assert rows and 'WARMIND_SECOND_PASS_SOURCE_SHA256 f2c98a8cb8e38ae4b87e1236e587d40cf514a71d3223fce2994ede1d78e52099' in output
(root/'original-context.json.gz').write_bytes(gzip.compress((json.dumps(rows,indent=2)+'\n').encode(),mtime=0))
f1=collections.defaultdict(list);f2=collections.defaultdict(list);allf2=collections.defaultdict(list);families=collections.Counter();f5=collections.defaultdict(list)
for x in rows:
 if x.get('direction')!='output':continue
 for r in x.get('records',[]):
  k=r['sensor'];ident=f'{k["key"]:08x}:{k["variant"]}:{k["index"]}'
  families[(f'{k["key"]:08x}',k['variant'])]+=1
  if k['key']==0x85639451 and k['variant']==1 and any(n>0 for n in (r.get('desired_counts') or [])):f1[ident].append({'frame':x['frame'],'counts':r['desired_counts']})
  if k['key']==0x85639451 and k['variant']==2:
   allf2[ident].append({'frame':x['frame'],'bits':r['bits'],'enabled':r.get('enabled')})
   if r.get('enabled'):f2[ident].append(x['frame'])
  if k['variant']==5 and r.get('sequence_state',{}).get('Marker',255)!=255:
   f5[ident].append({'frame':x['frame'],**r['sequence_state']})
census={'source_sha256':'f2c98a8cb8e38ae4b87e1236e587d40cf514a71d3223fce2994ede1d78e52099','scan':'Complete original file to EOF, frames54800–62000 scoped to85639451/82945a01/79d97fdd; frame order sorted after full scan because transport file is connection-grouped.','source_rows':len(rows),'frame_bounds':[min(x['frame'] for x in rows),max(x['frame'] for x in rows)],'authority_family_counts':[{'registry':k[0],'family':k[1],'records':v} for k,v in sorted(families.items())],'positive_private_f1':dict(f1),'positive_private_f2':dict(f2),'all_private_f2':dict(allf2),'positive_f1_identity_count':len(f1),'positive_f2_identity_count':len(f2),'local_narrative_active_f5':dict(f5),'scoped_f6_f11_f40_record_count':sum(v for (reg,fam),v in families.items() if fam in [6,11,40]),'limits':['A positive demand is not a kill count or visible-actor census.','The ordinary trace does not exhaust quest/difficulty variants.','Original cold58400 positive F1:11/12 are startup constructor states;14 later vectors are the private writer oracle.','Native actor45 has only a false58400 constructor, with no ordinary positive demand for F1:44.']}
assert len(f2)==6 and set(f2)=={f'85639451:2:{i}' for i in [23,25,27,29,41,43]}
assert len(f1)==16 and '85639451:1:44' not in f1
assert all(not x.get('enabled') for x in allf2['85639451:2:45'])
(root/'full-authority-census.json').write_text(json.dumps(census,indent=2)+'\n')
quota=[]
for x in rows:
 if x.get('direction')!='input':continue
 for z in x.get('records',[]):
  k=z.get('record',{}).get('sensor',{});s=z.get('squad_state',{})
  if k.get('key')==0x85639451 and k.get('variant')==1 and k.get('index') in [30,31,32] and s.get('ConsumedByTemplate') is not None:
   quota.append({'frame':x['frame'],'index':k['index'],'sequence':z['record']['sequence'],'generation':s.get('Generation'),'consumed':s['ConsumedByTemplate'],'reference_matched':s.get('ReferenceMatchedMemberCount'),'alert_state':s.get('AlertState'),'record':z['record']})
last={}
for x in quota:
 if x['frame']<59594:last[x['index']]=x
assert last[32]['frame']==59584 and last[32]['consumed']==[2,0,0]
q={'decision':'Reject full-cohort-quota as original wave2 producer; partial group32 quota is positively observed before next-wave demand. Do not infer a smaller arbitrary threshold.','wave2_first_demand':{'frame':59594,'sensor':'85639451:1:33','desired_counts':[4,1]},'latest_consumed_before_next_demand':last,'group32_original_desired':{'frame':59228,'counts':[3,0,1]},'group32_final_consumed':next(x for x in quota if x['index']==32 and x['frame']==59661),'original_nested_reports':quota,'not_death_credit':'Consumed quota can reflect failed spawn or retirement. This comparison tests quota completeness only and does not award kills, XP, or classify the cause of consumption.','missing_discriminator':'An independently source-qualified original threshold/task callback or decoded AI subordinate meaning, not elapsed60s or a convenient selection of groups30/31.'}
(root/'nested-quota-discriminator.json').write_text(json.dumps(q,indent=2)+'\n')
flow=marked('WARMIND_AV_PRIVATE_FLOW');guard=marked('WARMIND_AV_GUARD_TERMINAL');assert len(flow)==len(guard)==1
flow,guard=flow[0],guard[0]
(root/'actual-writer-output.json.gz').write_bytes(gzip.compress((json.dumps({'flow':flow,'guard':guard},indent=2)+'\n').encode(),mtime=0))
def actor_enabled(row):
 b=base64.b64decode(row['Record']['Data']);s=''.join(f'{x:08b}' for x in b);i=2
 if s[i]=='1':i+=32
 else:i+=1
 return s[i+5]=='1'
actual=collections.defaultdict(list)
for r in flow['population_observations']:
 k=r['Key']
 if k['key']==0x85639451 and k['variant']==2 and r['Record']['Bits']>2:
  actual[f'{k["key"]:08x}:{k["variant"]}:{k["index"]}'].append({'header':r['Header'],'enabled':actor_enabled(r)})
positive={k for k,v in actual.items() if any(x['enabled'] for x in v)}
assert positive==set(f2),(positive,set(f2))
comparison={'result':'Full original positive actor identity set equals actual registered private successful-writer positive set. No uncovered actor was found.','expected_positive_actors':sorted(f2),'actual_positive_actors':sorted(positive),'positive_actor_count':len(positive),'actual_actor_rows':dict(actual),'original_route_inputs':flow['original_route_input_messages'],'canonical_defense_probe_messages':flow['canonical_defense_probe_messages'],'original_positive_vectors_checked':flow['captured_positive_vectors_checked'],'fixture_actor_states_checked':flow['captured_actor_states_checked'],'completed_phase':flow['final_state']['phase'],'award_receipt_found':flow['award_receipt_found'],'limits':flow['limits'],'control_provenance':'Prior independent actual-writer wave02c omission control already fails this unchanged test; no new production or test improvement is claimed, so no duplicate shared-source mutation was requested.'}
assert comparison['positive_actor_count']==6 and comparison['original_positive_vectors_checked']==14 and comparison['award_receipt_found']
(root/'whole-capture-writer-comparison.json').write_text(json.dumps(comparison,indent=2)+'\n')
emissions=[]
for name,data in [('WARMIND_AV_PRIVATE_FLOW',flow),('WARMIND_AV_GUARD_TERMINAL',guard)]:
 for row in data['observations']:
  k=row['Key'];s=row['State'];emissions.append({'controller_key':f'{k["key"]:08x}:{k["variant"]}:{k["index"]}','marker':s['Marker'],'arguments':s['Arguments'],'time_us':row['At']//1000,'source':name,'refresh':row['Refresh'],'header_sequence':row['Header'],'start_tick':s['StartTick']})
runtime={'runtime_kind':'offline_registered_mission_actual_selected_writer','presentation_emissions':emissions,'source_log_sha256':hashlib.sha256(log.read_bytes()).hexdigest(),'limits':flow['limits']+['Upper-room original clock/replacement-header assertions retained unchanged; no audible improvement claimed.']}
(root/'final-runtime.json').write_text(json.dumps(runtime,indent=2)+'\n')
summary={'passed_cases':len([x for x in go if x['Action']=='pass' and x.get('Test')]),'passed_top_level':len([x for x in go if x['Action']=='pass' and x.get('Test') and '/' not in x['Test']]),'failed':[x for x in go if x['Action']=='fail'],'package_results':[x for x in go if x['Action'] in ['pass','fail'] and not x.get('Test')],'actual_f5_observations':len(emissions),'source_rows':len(rows),'capture_sha256_verified':True,'retained_replacement_header_logs':[x for x in output.splitlines() if 'WARMIND_REPLACEMENT_HEADER' in x]}
assert not summary['failed']
(root/'focused-summary.json').write_text(json.dumps(summary,indent=2)+'\n')
print(json.dumps({'census':{k:census[k] for k in ['source_rows','frame_bounds','positive_f1_identity_count','positive_f2_identity_count','scoped_f6_f11_f40_record_count']},'tests':summary['passed_cases'],'top_level':summary['passed_top_level'],'actual_f5_observations':len(emissions)}))
