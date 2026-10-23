import gzip,hashlib,json,os,subprocess,time
from pathlib import Path
source=Path('/tmp/d1-mission-second-pass-20261023/last-array/source');base=Path('/tmp/d1-strike-second-pass-20261022/integration-final/source');r=Path('/mnt/nas/srv/tmp/d1-mission-second-pass-20261023/assets/last-array')
env=dict(os.environ,GOMAXPROCS='2',GOCACHE='/home/nickgregory/.cache/go-build',GOTMPDIR='/tmp/d1-mission-second-pass-20261023/last-array/go-tmp')
paths=['v2/internal/bap/last_array.go','v2/internal/bap/last_array_presentation.go','v2/internal/game/scripts/last_array.js'];original={p:(source/p).read_bytes() for p in paths};sha=lambda b:hashlib.sha256(b).hexdigest();receipts=[]
try:
 for name,expected in [('old-policy','retail controller transition count'),('stop-before-active63','real script differs from retail anchor'),('finish-refresh-rearm','retained finish resurrected the music')]:
  for p,b in original.items():(source/p).write_bytes(b)
  if name=='old-policy':
   for p in paths:(source/p).write_bytes((base/p).read_bytes())
  elif name=='stop-before-active63':
   p=source/paths[2];s=p.read_text();block='''            common.presentation(ctx, "defense-clear");
            // The original active63 update precedes its explicit stop before
            // the player returns. The bank owns its40s tail, not this script.
            effect("music-stop");''';assert s.count(block)==1
   p.write_text(s.replace(block,'''            effect("music-stop");
            common.presentation(ctx, "defense-clear");'''))
  else:
   p=source/paths[1];s=p.read_text();line='stop || state["defenseComplete"] == true || state["completed"] == true';assert s.count(line)==1;p.write_text(s.replace(line,'stop || state["completed"] == true'))
  cmd=['go','test','-json','./v2/internal/bap','-run','^TestLastArrayAVDefenseClearWritesOriginalMusicEndingBeforeReturn$/successful-writer$','-count=1','-v','-timeout=120s'];log=r/(name+'-control.jsonl');start=time.time()
  with log.open('w') as out:result=subprocess.run(cmd,cwd=source,env=env,stdout=out,stderr=subprocess.STDOUT)
  data=log.read_bytes();rows=[json.loads(x) for x in data.decode().splitlines() if x.startswith('{')];output=''.join(x.get('Output','') for x in rows);receipt={'control':name,'command':cmd,'exit_code':result.returncode,'expected_failure':expected,'expected_failure_observed':expected in output,'elapsed_seconds':time.time()-start,'log_sha256':sha(data),'mutant_source_hashes':{p:sha((source/p).read_bytes()) for p in paths}};receipts.append(receipt);(r/(name+'-control.jsonl.gz')).write_bytes(gzip.compress(data,mtime=0));print(json.dumps(receipt),flush=True)
  assert result.returncode!=0 and receipt['expected_failure_observed'],output[-3000:]
finally:
 for p,b in original.items():(source/p).write_bytes(b)
 receipt={'controls':receipts,'restored_exact':all((source/p).read_bytes()==b for p,b in original.items()),'restored_source_hashes':{p:sha(b) for p,b in original.items()}}
 (r/'control-receipt.json').write_text(json.dumps(receipt,indent=2)+'\n');print('source_restored_exact',receipt['restored_exact'],flush=True)
