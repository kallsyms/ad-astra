"""Export actual successful writer records from immutable go-test JSON logs."""
from pathlib import Path
import gzip
import hashlib
import json
ROOT=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/dark-within')
log=ROOT/'final-restored-focused.jsonl'
rows=[json.loads(line) for line in log.read_text().splitlines() if line.startswith('{')]
output=''.join(row.get('Output','') for row in rows)
runtime=[]
for prefix in ['DARK_WITHIN_AV_PRIVATE_FLOW','DARK_WITHIN_AV_COMPLETION']:
 matches=[json.loads(line.split(prefix+' ',1)[1]) for line in output.splitlines() if prefix+' ' in line]
 assert len(matches)==1,(prefix,len(matches))
 runtime.append((prefix,matches[0]))
emissions=[]
for case,data in runtime:
 for row in data['observations']:
  key=row['Key'];state=row['State']
  emissions.append(dict(controller_key=f'{key["key"]:08x}:{key["variant"]}:{key["index"]}',marker=state['Marker'],arguments=state['Arguments'],time_us=row['At']//1000,source=case,refresh=row['Refresh'],header_sequence=row['Header'],start_tick=state['StartTick']))
report=dict(runtime_kind='offline_registered_mission_actual_selected_writer',presentation_emissions=emissions,source_log_sha256=hashlib.sha256(log.read_bytes()).hexdigest(),limits=['Private Lunar flow starts at declared admission; terminal case starts at declared combat cutoff.','Actual output is separate from audible/native acceptance and exact original callback timing.'])
(ROOT/'final-runtime.json').write_text(json.dumps(report,indent=2)+'\n')
(ROOT/'trusted-audio-coverage.json').write_text(json.dumps(['8bd80dbe:5:'+str(index) for index in [4,5,7,8,9,10,11,13,14]]+['41d61614:5:45'],indent=2)+'\n')
summary=dict(command='GOMAXPROCS=4 GOCACHE=/home/nickgregory/.cache/go-build GOTMPDIR=/tmp/d1-story-av-20261022/dark-within/go-tmp go test -json ./v2/internal/bap ./v2/internal/game -run "TestDarkWithin|TestLegacyDarkWithin|TestEarthMoonRetailDarkWithin|TestEarthMoonRetailStartupSeparatesLandingPresentation/dark-within|TestEarthMoonCheckpoint" -count=1 -v -timeout=90s',source_log_sha256=report['source_log_sha256'],passed_tests=[row['Test'] for row in rows if row['Action']=='pass' and row.get('Test')],failed_tests=[row.get('Test') for row in rows if row['Action']=='fail'],package_results=[row for row in rows if row['Action'] in ['pass','fail'] and not row.get('Test')],private_flow_checks={key:runtime[0][1][key] for key in ['captured_positive_vectors_checked','captured_actor_states_checked']},emissions=len(emissions))
(ROOT/'final-focused-receipt.json').write_text(json.dumps(summary,indent=2)+'\n')
for case,data in runtime:
 (ROOT/(case.lower()+'.json.gz')).write_bytes(gzip.compress((json.dumps(data,indent=2)+'\n').encode(),mtime=0))
print(json.dumps(dict(tests=len(summary['passed_tests']),failures=summary['failed_tests'],emissions=len(emissions),checks=summary['private_flow_checks'])))
