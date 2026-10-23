import pathlib,os,json,hashlib,subprocess
root=pathlib.Path('/tmp/d1-strike-second-pass-20261022/shadow-thief/source');assets=pathlib.Path('/mnt/nas/srv/tmp/d1-strike-second-pass-20261022/assets/shadow-thief/followup-passive-proof');accepted=assets.parent/'verified-extraction/source';js=root/'v2/internal/game/scripts/shadow_thief.js';go=root/'v2/internal/bap/shadow_thief.go';recovery=root/'v2/internal/bap/shadow_thief_recovery.go';original={p:p.read_bytes() for p in [js,go,recovery]};env=os.environ|{'GOMAXPROCS':'2','GOTMPDIR':'/tmp/d1-strike-second-pass-20261022/shadow-thief/go-tmp','GOCACHE':'/home/nickgregory/.cache/go-build'};rows=[]
try:
 for name,pattern in [('old-active-key-selector','TestShadowPassiveRecoveryFirstHeld'),('block-all-issued-requests','TestShadowPassiveRecoveryFirstHeld'),('omit-passive-optin','TestShadowPassiveRecoveryFirstHeld'),('restore-local-retirement-producer','TestShadowPassiveRecoveryStopsNewLegacy')]:
  for p,b in original.items():p.write_bytes(b)
  if name=='old-active-key-selector':
   s=js.read_text();old=(accepted/js.relative_to(root)).read_text();a=old.index('    function rememberUnavailableActor() {');b=old.index('    function recoverUnavailableActor()',a);c=s.index('    function rememberUnavailableActor() {');d=s.index('    function recoverUnavailableActor()',c);js.write_text(s[:c]+old[a:b]+s[d:])
  elif name=='block-all-issued-requests':js.write_text(js.read_text().replace('function rememberUnavailableActor() {','function rememberUnavailableActor() {\n        if (ctx.state.actorRecoveryPending && ctx.state.actorRecoveryPending.issued) return;',1))
  elif name=='omit-passive-optin':go.write_text(go.read_text().replace(', TrackActorAvailability: true','',1))
  elif name=='restore-local-retirement-producer':recovery.write_bytes((accepted/recovery.relative_to(root)).read_bytes())
  cmd=['go','test','./v2/internal/bap','-run',pattern,'-count=1','-timeout=90s','-json'];log=assets/('control-'+name+'.jsonl')
  with log.open('wb') as f:r=subprocess.run(cmd,cwd=root,env=env,stdout=f,stderr=subprocess.STDOUT,timeout=180)
  es=[json.loads(x) for x in log.read_text().splitlines() if x.startswith('{')];row={'control':name,'command':cmd,'exit_code':r.returncode,'failed':[x.get('Test') for x in es if x.get('Action')=='fail' and x.get('Test')],'log':log.name,'sha256':hashlib.sha256(log.read_bytes()).hexdigest()};rows.append(row);print(json.dumps(row),flush=True)
finally:
 for p,b in original.items():p.write_bytes(b)
 (assets/'control-summary.json').write_text(json.dumps({'controls':rows,'production_restored':all(p.read_bytes()==b for p,b in original.items())},indent=2)+'\n')
checks=[('final-tests.jsonl',['go','test','./v2/internal/bap','./v2/internal/game','-run','TestShadow|TestAuthoredStrikePassiveActorAvailability|TestNormalEarnedPendingReconnectKeepsResultsAfterPlayerReadmission|TestNormalUnfinishedReconnectRetriesPlayerAdmission|TestMissionRewardEncodingMatchesHardware|TestEarnedDirectorCheckpointControlsInitialAdmission','-count=1','-timeout=180s','-json']),('final-build.log',['go','build','-o',str(assets/'final-server'),'./v2/cmd/d1-v2-server'])];receipt=[]
for log,cmd in checks:
 with (assets/log).open('wb') as f:r=subprocess.run(cmd,cwd=root,env=env,stdout=f,stderr=subprocess.STDOUT,timeout=300)
 row={'log':log,'command':cmd,'exit_code':r.returncode,'sha256':hashlib.sha256((assets/log).read_bytes()).hexdigest()};receipt.append(row);print(json.dumps(row),flush=True)
 if r.returncode:break
(assets/'final-command-receipt.json').write_text(json.dumps({'checks':receipt,'environment':{'GOMAXPROCS':2,'GOTMPDIR':env['GOTMPDIR'],'GOCACHE':env['GOCACHE']}},indent=2)+'\n')
