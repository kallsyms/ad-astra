"""Remove only the earned first-to-second film dispatch in isolated source, then restore."""
from pathlib import Path
import hashlib,json,os,subprocess
source=Path('/tmp/d1-story-av-20261022/awoken/source');out=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/awoken/controls');out.mkdir(exist_ok=False)
p=source/'v2/internal/bap/awoken.go';baseline=p.read_bytes();needle='        ctx.emit("cinematic.activate", {id:"second"});';assert baseline.decode().count(needle)==1
modified=baseline.decode().replace(needle,'        // Deliberate isolated removal: no second-film dispatch.').encode()
env=dict(os.environ,GOMAXPROCS='4',GOCACHE='/home/nickgregory/.cache/go-build',GOTMPDIR='/tmp/d1-story-av-20261022/awoken/go-tmp');log=out/'second-film-dispatch-removed.jsonl'
try:
 p.write_bytes(modified)
 with log.open('w') as f:r=subprocess.run(['go','test','-json','./v2/internal/bap','-run','^TestAwokenAVFrozenSecondFilmHandoffActualWriter$','-count=1','-v','-timeout=60s'],cwd=source,env=env,stdout=f,stderr=subprocess.STDOUT)
finally:p.write_bytes(baseline)
events=[json.loads(s) for s in log.read_text().splitlines() if s.startswith('{')];diagnostic='first retirement produced no second-scene write';valid=r.returncode==1 and any(e.get('Action')=='fail' and e.get('Test')=='TestAwokenAVFrozenSecondFilmHandoffActualWriter' for e in events) and any(diagnostic in e.get('Output','') for e in events)
receipt=dict(semantic_failure=valid,expected_diagnostic=diagnostic,returncode=r.returncode,restored=p.read_bytes()==baseline,source_sha256=hashlib.sha256(baseline).hexdigest(),mutated_sha256=hashlib.sha256(modified).hexdigest(),log_sha256=hashlib.sha256(log.read_bytes()).hexdigest(),scope='Isolated Awoken dispatch control; local production unchanged.')
(out/'receipt.json').write_text(json.dumps(receipt,indent=2)+'\n');assert valid and receipt['restored'];print(json.dumps(receipt))
