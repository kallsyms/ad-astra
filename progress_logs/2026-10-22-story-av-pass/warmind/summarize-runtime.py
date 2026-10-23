"""Export actual successful writer records from immutable go-test JSON."""
from pathlib import Path
import gzip,hashlib,json
ROOT=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/warmind')
def runtime_from(log,prefix):
 rows=[json.loads(x) for x in log.read_text().splitlines() if x.startswith('{')]
 output=''.join(x.get('Output','') for x in rows)
 records=[json.loads(x.split(prefix+' ',1)[1]) for x in output.splitlines() if prefix+' ' in x]
 assert len(records)==1,(log,prefix,len(records))
 return rows,records[0]
def emit(data,source):
 out=[]
 for row in data['observations']:
  key=row['Key'];state=row['State']
  out.append(dict(controller_key=f'{key["key"]:08x}:{key["variant"]}:{key["index"]}',marker=state['Marker'],arguments=state['Arguments'],time_us=row['At']//1000,source=source,refresh=row['Refresh'],header_sequence=row['Header'],start_tick=state['StartTick']))
 return out
log=ROOT/'final-restored-focused.jsonl'
rows,flow=runtime_from(log,'WARMIND_AV_PRIVATE_FLOW')
_,guard=runtime_from(log,'WARMIND_AV_GUARD_TERMINAL')
_,before=runtime_from(ROOT/'prior-producer-runtime.jsonl','WARMIND_AV_PRIVATE_FLOW')
for name,data,emissions,source_log in [('final-runtime',flow,emit(flow,'WARMIND_AV_PRIVATE_FLOW')+emit(guard,'WARMIND_AV_GUARD_TERMINAL'),log),('prior-runtime',before,emit(before,'WARMIND_AV_PRIOR_PRODUCER_FLOW'),ROOT/'prior-producer-runtime.jsonl')]:
 report=dict(runtime_kind='offline_registered_mission_actual_selected_writer',presentation_emissions=emissions,source_log_sha256=hashlib.sha256(source_log.read_bytes()).hexdigest(),limits=['Explicit private admission; public route is separate original regression coverage.','Defense uses current-published-generation canonical schema probes; route and Tap packets remain original.','Original mask1 is silent native arming, so no audible improvement is credited.'])
 (ROOT/(name+'.json')).write_text(json.dumps(report,indent=2)+'\n')
(ROOT/'trusted-audio-coverage.json').write_text(json.dumps(['82945a01:5:'+str(i) for i in [16,18,19,20,22,23,24]]+['85639451:5:46'],indent=2)+'\n')
summary=dict(command='GOMAXPROCS=4 GOCACHE=/home/nickgregory/.cache/go-build GOTMPDIR=/tmp/d1-story-av-20261022/warmind/go-tmp go test -json ./v2/internal/bap ./v2/internal/game -run "TestWarmind|TestLegacyWarmind|TestEarthMoonRetailWarmind|TestEarthMoonRetailStartupSeparatesLandingPresentation/warmind|TestEarthMoonCheckpoint" -count=1 -v -timeout=90s',source_log_sha256=hashlib.sha256(log.read_bytes()).hexdigest(),passed_tests=[x['Test'] for x in rows if x['Action']=='pass' and x.get('Test')],failed_tests=[x.get('Test') for x in rows if x['Action']=='fail'],package_results=[x for x in rows if x['Action'] in ['pass','fail'] and not x.get('Test')],private_flow_checks={key:flow[key] for key in ['original_route_input_messages','canonical_defense_probe_messages','captured_positive_vectors_checked','captured_actor_states_checked','award_receipt_found']},actual_f5_observations=len(flow['observations'])+len(guard['observations']))
(ROOT/'final-focused-receipt.json').write_text(json.dumps(summary,indent=2)+'\n')
for name,data in [('warmind_av_private_flow',flow),('warmind_av_guard_terminal',guard)]:
 (ROOT/(name+'.json.gz')).write_bytes(gzip.compress((json.dumps(data,indent=2)+'\n').encode(),mtime=0))
print(json.dumps(dict(tests=len(summary['passed_tests']),failures=summary['failed_tests'],checks=summary['private_flow_checks'])))
