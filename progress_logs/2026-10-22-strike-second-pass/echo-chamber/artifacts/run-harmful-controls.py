import subprocess,json,hashlib,pathlib,os
root=pathlib.Path('/tmp/d1-strike-second-pass-20261022/echo-chamber/source');assets=pathlib.Path('/mnt/nas/srv/tmp/d1-strike-second-pass-20261022/assets/echo-chamber');base=pathlib.Path('/tmp/d1-story-av-20261022/integration-final/source');js=root/'v2/internal/game/scripts/echo_chamber.js';go=root/'v2/internal/bap/echo_chamber.go';original={p:p.read_bytes() for p in [js,go]};env=os.environ|{'GOMAXPROCS':'2','GOTMPDIR':'/tmp/d1-strike-second-pass-20261022/echo-chamber/go-tmp','GOCACHE':'/home/nickgregory/.cache/go-build'};out=[]
cases=[
 ('original-policy','TestEchoSecondPassCancellable|TestEchoSecondPassNative|TestEchoSecondPassTravelNarrationUses|TestEchoSecondPassExport',None),
 ('drop-pending-classifier','TestEchoSecondPassCancellable',None),
 ('retire-intro-on-proposal','TestEchoSecondPassCancellable',None),
 ('organic-too-early','TestEchoSecondPassTravelNarrationUses',None),
 ('omit-bridge','TestEchoSecondPassTravelNarrationUses',None),
 ('swap-travel-cues','TestEchoSecondPassTravelNarrationUses|TestEchoSecondPassExport',None)]
try:
 for name,pattern,_ in cases:
  for p,b in original.items():p.write_bytes(b)
  if name=='original-policy':
   js.write_bytes((base/js.relative_to(root)).read_bytes());go.write_bytes((base/go.relative_to(root)).read_bytes())
  elif name=='drop-pending-classifier':
   s=go.read_text();start=s.index('\tif interrupted {\n',s.index('func echoChamberMusicCommands'));end=s.index('\n\t}',start)+3;s=s[:start]+s[end:];go.write_text(s)
  elif name=='retire-intro-on-proposal':
   s=js.read_text().replace('if (MissionCommon.interruptCheckpoint(ctx.state, event)) {','if (MissionCommon.interruptCheckpoint(ctx.state, event)) {\n                ctx.state.musicIntroRetired = true;',1);js.write_text(s)
  elif name=='organic-too-early':js.write_text(js.read_text().replace('ctx.state.southernGate === 2) present("organic-vex")','ctx.state.southernGate === 1) present("organic-vex")',1))
  elif name=='omit-bridge':js.write_text(js.read_text().replace('present("bridge");','// deliberately omitted bridge control',1))
  elif name=='swap-travel-cues':js.write_text(js.read_text().replace('present("organic-vex")','present("SWAP")').replace('present("ascent")','present("organic-vex")').replace('present("SWAP")','present("ascent")'))
  log=assets/('control-'+name+'.jsonl');cmd=['go','test','./v2/internal/bap','-run',pattern,'-count=1','-timeout=60s','-json']
  with log.open('wb') as f:r=subprocess.run(cmd,cwd=root,env=env,stdout=f,stderr=subprocess.STDOUT,timeout=140)
  es=[json.loads(x) for x in log.read_text().splitlines() if x.startswith('{')];failed=[x.get('Test') for x in es if x.get('Action')=='fail' and x.get('Test')];row={'control':name,'command':cmd,'exit_code':r.returncode,'failed':failed,'log':log.name,'sha256':hashlib.sha256(log.read_bytes()).hexdigest(),'mutated_sha256':{str(p.relative_to(root)):hashlib.sha256(p.read_bytes()).hexdigest() for p in original}};out.append(row);print(json.dumps(row),flush=True)
finally:
 for p,b in original.items():p.write_bytes(b)
 (assets/'harmful-control-summary.json').write_text(json.dumps({'controls':out,'production_restored':all(p.read_bytes()==b for p,b in original.items())},indent=2)+'\n')
