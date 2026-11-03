from pathlib import Path
import hashlib,json,os,subprocess,time
O=Path('/tmp/d1-candidate142-binding200');N=Path('/tmp/d1-candidate142-binding204');S=N/'source204'
manifest=json.loads((N/'input204.json').read_text());digest=manifest['source_digest']
env=dict(os.environ,GOMAXPROCS='2',CANDIDATE007_FIXTURE_DB='/tmp/d1-crota-candidate003/source-cursor.sqlite',CANDIDATE142_DEPLOYMENT=str(N/'deployment199.json'))
env['CANDIDATE007_QUEUED_OUTPUT']=str(N/'queued205.json')
results=[]
for label,cmd in [('focused205',['go','test','-p','2','-count=1','-v','-run','^TestCandidate(007|142)','./v2/internal/bap']),('race205',['go','test','-race','-p','2','-count=1','-run','^TestCandidate(007|142)','./v2/internal/bap']),('staticcheck205',['go','run','-p','2','honnef.co/go/tools/cmd/staticcheck@v0.8.1','./v2/internal/bap']),('build205',['go','build','-p','2','-o',str(N/'server205'),'./v2/cmd/d1-v2-server'])]:
 t=time.time();p=subprocess.run(cmd,cwd=S,env=env,capture_output=True,text=True);log=p.stdout+p.stderr;(N/(label+'.log')).write_text(log)
 r=dict(label=label,argv=cmd,exit=p.returncode,seconds=time.time()-t,log_sha256=hashlib.sha256(log.encode()).hexdigest());results.append(r);(N/'results205.json').write_text(json.dumps(results,indent=2)+'\n');print(json.dumps(r),flush=True)
 if p.returncode:raise RuntimeError(label+' failed: '+log[-1500:])
x=dict(status='PASS',source=str(S),source_digest=digest,binary_sha256=hashlib.sha256((N/'server205').read_bytes()).hexdigest(),manifest_sha256=hashlib.sha256((N/'input204.json').read_bytes()).hexdigest(),results=results,preimage_scope_refusal=str(O/'preimage199.log'),supersedes_test='200 map-key fixture correction retained;204 missing required queued-output environment only; actual source unchanged')
(N/'build-receipt205.json').write_text(json.dumps(x,indent=2)+'\n');print(json.dumps(x),flush=True)
