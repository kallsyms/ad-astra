import pathlib,subprocess,os,json,hashlib
root=pathlib.Path('/tmp/d1-strike-second-pass-20261022/echo-chamber/source');assets=pathlib.Path('/mnt/nas/srv/tmp/d1-strike-second-pass-20261022/assets/echo-chamber');p=root/'v2/internal/bap/echo_chamber.go';b=p.read_bytes();env=os.environ|{'GOMAXPROCS':'2','GOTMPDIR':'/tmp/d1-strike-second-pass-20261022/echo-chamber/go-tmp','GOCACHE':'/home/nickgregory/.cache/go-build'}
try:
 s=b.decode();needle='interrupted = !authoredStrikePendingCohortCheckpoint(';assert needle in s;s=s.replace(needle,'interrupted = true || !authoredStrikePendingCohortCheckpoint(',1);p.write_text(s)
 log=assets/'control-drop-pending-classifier-v2.jsonl';cmd=['go','test','./v2/internal/bap','-run','TestEchoSecondPassCancellable','-count=1','-timeout=60s','-json']
 with log.open('wb') as f:r=subprocess.run(cmd,cwd=root,env=env,stdout=f,stderr=subprocess.STDOUT,timeout=140)
 es=[json.loads(x) for x in log.read_text().splitlines() if x.startswith('{')];row={'control':'drop-pending-classifier-v2','command':cmd,'exit_code':r.returncode,'failed':[x.get('Test') for x in es if x.get('Action')=='fail' and x.get('Test')],'log':log.name,'sha256':hashlib.sha256(log.read_bytes()).hexdigest(),'mutation':'Retain compile-valid scene-index/reference expression but force interrupted=true; actual queued registered refresh should close F11 and fail3stages.'};(assets/'classifier-control-v2.json').write_text(json.dumps(row,indent=2)+'\n');print(json.dumps(row),flush=True)
finally:p.write_bytes(b)
checks=[('final-tests.jsonl',['go','test','./v2/internal/bap','./v2/internal/game','-run','TestEcho|TestOrdinaryStrikePresentationSourceAndColdRegistration|TestNormalEarnedPendingReconnectKeepsResultsAfterPlayerReadmission|TestNormalUnfinishedReconnectRetriesPlayerAdmission|TestMissionRewardEncodingMatchesHardware|TestEarnedDirectorCheckpointControlsInitialAdmission','-count=1','-timeout=180s','-json']),('final-build.log',['go','build','-o',str(assets/'final-server'),'./v2/cmd/d1-v2-server'])]
results=[]
for name,cmd in checks:
 with (assets/name).open('wb') as f:r=subprocess.run(cmd,cwd=root,env=env,stdout=f,stderr=subprocess.STDOUT,timeout=300)
 results.append({'log':name,'command':cmd,'exit_code':r.returncode,'sha256':hashlib.sha256((assets/name).read_bytes()).hexdigest()});print(json.dumps(results[-1]),flush=True)
 if r.returncode:break
(assets/'final-command-receipt.json').write_text(json.dumps({'checks':results,'source_paths':{'source':str(root),'go_tmp':env['GOTMPDIR']},'GOMAXPROCS':2},indent=2)+'\n')
