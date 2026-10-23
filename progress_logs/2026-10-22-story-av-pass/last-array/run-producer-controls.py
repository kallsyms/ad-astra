"""Exact intake baseline plus two source removal controls; restore all bytes."""
from pathlib import Path
import hashlib,json,os,subprocess
SOURCE=Path('/tmp/d1-story-av-20261022/last-array/source')
SEED=Path('/tmp/d1-story-av-20261022/integration-midpass/source')
ROOT=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/last-array')
digest=lambda b:hashlib.sha256(b).hexdigest()
env=dict(os.environ,GOMAXPROCS='4',GOCACHE='/home/nickgregory/.cache/go-build',GOTMPDIR='/tmp/d1-story-av-20261022/last-array/go-tmp')
files=['v2/internal/bap/last_array.go','v2/internal/bap/last_array_population.go','v2/internal/game/scripts/last_array.js','v2/internal/game/last_array_definition.go']
original={f:(SOURCE/f).read_bytes()for f in files}
fixture=SOURCE/'v2/internal/bap/last_array_av_source_test.go';fixture_bytes=fixture.read_bytes()
report_driver=SOURCE/'v2/internal/bap/last_array_av_prior_export_test.go'
receipts=[]
def run(label,test,expected=None):
 log=ROOT/(label+'.jsonl');command=['go','test','-json','./v2/internal/bap','-run','^'+test+'$','-count=1','-v','-timeout=90s']
 with log.open('w')as stream:r=subprocess.run(command,cwd=SOURCE,env=env,stdout=stream,stderr=subprocess.STDOUT)
 rows=[json.loads(l)for l in log.read_text().splitlines()if l.startswith('{')]
 output=''.join(x.get('Output','')for x in rows)
 receipt=dict(label=label,command=command,exit_code=r.returncode,log_sha256=digest(log.read_bytes()),expected_failure=expected,expected_failure_observed=expected in output if expected else None)
 receipts.append(receipt)
 if expected:assert r.returncode!=0 and receipt['expected_failure_observed'],receipt
 else:assert r.returncode==0,receipt
 return receipt
try:
 prior=ROOT/'prior-producer-runtime.jsonl'
 if not prior.exists():
  for f in files:(SOURCE/f).write_bytes((SEED/f).read_bytes())
  fixture.rename(fixture.with_suffix('.go.txt'))
  report_driver.write_bytes((ROOT/'prior-producer.go.txt').read_bytes())
  run('prior-producer-runtime','TestLastArrayAVPriorProducerRuntime')
  for f,b in original.items():(SOURCE/f).write_bytes(b)
  fixture.with_suffix('.go.txt').rename(fixture)
  report_driver.unlink()
 else:
  priorrows=[json.loads(l)for l in prior.read_text().splitlines()if l.startswith('{')]
  assert any(r.get('Action')=='pass' and r.get('Test')=='TestLastArrayAVPriorProducerRuntime' for r in priorrows)
  receipts.append(dict(label='prior-producer-runtime',reused_immutable=True,log_sha256=digest(prior.read_bytes())))
 path=SOURCE/'v2/internal/game/scripts/last_array.js'
 text=original[files[2]].decode()
 needle='ctx.state.routeReleased.corridor = true;\n                effect("route");'
 assert text.count(needle)==1
 path.write_text(text.replace(needle,'ctx.state.routeReleased.corridor = true;'))
 run('constructor-route-removed-control-v2','TestLastArrayAVFiniteSourceCohortsAndEarnedOutdoorRelease','private admission omitted constructor corridor cohort')
 path.write_bytes(original[files[2]])
 needle='// A new echoed authority asks for current occupancy'
 a=text.index(needle);b=text.index('renewArrayMonitors();',a)
 mutant=text[:b]+text[b:].replace('renewArrayMonitors();','',1)
 path.write_text(mutant)
 run('post-tap-rearm-removed-control-v2','TestLastArrayAVFiniteSourceCohortsAndEarnedOutdoorRelease','pre-tap monitor occurrence borrowed later eligibility')
finally:
 for f,b in original.items():(SOURCE/f).write_bytes(b)
 if fixture.with_suffix('.go.txt').exists():fixture.with_suffix('.go.txt').unlink()
 fixture.write_bytes(fixture_bytes)
 report_driver.unlink(missing_ok=True)
 restored={f:digest((SOURCE/f).read_bytes())for f in files}
 (ROOT/'producer-controls-v2.json').write_text(json.dumps(dict(runs=receipts,source_restored_exact=all((SOURCE/f).read_bytes()==b for f,b in original.items()),restored_hashes=restored),indent=2)+'\n')
print(json.dumps(dict(runs=len(receipts),restored=True)))
