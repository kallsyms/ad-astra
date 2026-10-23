"""Falsify only the two new writer boundaries; restore exact shared source afterward."""
from pathlib import Path
import hashlib,json,os,subprocess
source=Path('/tmp/d1-story-av-20261022/speaker/source')
root=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/speaker/controls');root.mkdir(exist_ok=False)
p=source/'v2/internal/bap/mission_cinematic.go';baseline=p.read_bytes()
env=dict(os.environ,GOMAXPROCS='4',GOCACHE='/home/nickgregory/.cache/go-build',GOTMPDIR='/tmp/d1-story-av-20261022/speaker/go-tmp')
cases=[('result-before-playback-removed', '''\tif definition.Result == missionCinematicResultBeforePlayback {
\t\tif err := a.publishMissionCinematicResult(ctx, s, state); err != nil {
\t\t\treturn err
\t\t}
\t}''', '// Deliberate offline removal control: omitted before-playback result.','result'),
('f6-playing-write-removed','\t\t{Role: 1, Registry: definition.Registry, Name: definition.SensorName, Family: 6, State: movie},','\t\t// Deliberate offline removal control: omitted actual F6 activation.','activation')]
rows=[]
for label,needle,replacement,subtest in cases:
 text=baseline.decode();assert text.count(needle)==1,label
 changed=text.replace(needle,replacement).encode();log=root/(label+'.jsonl')
 try:
  p.write_bytes(changed)
  with log.open('w') as out:
   result=subprocess.run(['go','test','-json','./v2/internal/bap','-run','^TestSpeakerAVActualWriterFrozenResultAndActivation$/^'+subtest+'$','-count=1','-v','-timeout=60s'],cwd=source,env=env,stdout=out,stderr=subprocess.STDOUT)
 finally:p.write_bytes(baseline)
 events=[json.loads(s) for s in log.read_text().splitlines() if s.startswith('{')]
 diagnostic='operation finished before selected publication'
 valid=result.returncode==1 and any(e.get('Action')=='fail' and e.get('Test','').endswith('/'+subtest) for e in events) and any(diagnostic in e.get('Output','') for e in events)
 row=dict(id=label,test='TestSpeakerAVActualWriterFrozenResultAndActivation/'+subtest,semantic_failure=valid,expected_diagnostic=diagnostic,exit_code=result.returncode,restored=p.read_bytes()==baseline,source_sha256=hashlib.sha256(baseline).hexdigest(),mutated_sha256=hashlib.sha256(changed).hexdigest(),log_sha256=hashlib.sha256(log.read_bytes()).hexdigest());rows.append(row)
 assert valid and row['restored'],row
(root/'receipt.json').write_text(json.dumps(dict(controls=rows,scope='Only isolated scratch shared-code mutations; local and released shared production files unchanged.'),indent=2)+'\n')
print(json.dumps(rows))
