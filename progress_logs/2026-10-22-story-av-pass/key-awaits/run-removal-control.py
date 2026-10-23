"""Validate the existing Key Awaits actual-admission test against a missing F6 write."""
from pathlib import Path
import hashlib,json,os,subprocess
source=Path('/tmp/d1-story-av-20261022/key-awaits/source');out=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/key-awaits/controls');out.mkdir(exist_ok=False)
p=source/'v2/internal/bap/mission_cinematic.go';baseline=p.read_bytes();needle='\t\t{Role: 1, Registry: definition.Registry, Name: definition.SensorName, Family: 6, State: movie},';assert baseline.decode().count(needle)==1
modified=baseline.decode().replace(needle,'\t\t// Deliberate isolated control: omitted actual F6 Playing write.').encode();env=dict(os.environ,GOMAXPROCS='4',GOCACHE='/home/nickgregory/.cache/go-build',GOTMPDIR='/tmp/d1-story-av-20261022/key-awaits/go-tmp');log=out/'f6-playing-write-removed.jsonl'
try:
 p.write_bytes(modified)
 with log.open('w') as f:r=subprocess.run(['go','test','-json','./v2/internal/bap','-run','^TestAKeyAwaitsNormalAdmissionAndOwnedRetirement$','-count=1','-v','-timeout=60s'],cwd=source,env=env,stdout=f,stderr=subprocess.STDOUT)
finally:p.write_bytes(baseline)
events=[json.loads(s) for s in log.read_text().splitlines() if s.startswith('{')];diagnostic='normal initial movie was substituted or failed to start';valid=r.returncode==1 and any(e.get('Action')=='fail' and e.get('Test')=='TestAKeyAwaitsNormalAdmissionAndOwnedRetirement' for e in events) and any(diagnostic in e.get('Output','') for e in events)
x=dict(semantic_failure=valid,expected_diagnostic=diagnostic,returncode=r.returncode,restored=p.read_bytes()==baseline,source_sha256=hashlib.sha256(baseline).hexdigest(),mutated_sha256=hashlib.sha256(modified).hexdigest(),log_sha256=hashlib.sha256(log.read_bytes()).hexdigest(),scope='Isolated actual Playing write removal; local/released shared production unchanged. Existing test reused, no new duplicate test.')
(out/'receipt.json').write_text(json.dumps(x,indent=2)+'\n');assert valid and x['restored'];print(json.dumps(x))
