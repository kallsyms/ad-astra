from pathlib import Path
import hashlib,json,os,subprocess,time
O=Path('/tmp/d1-candidate142-binding200');N=Path('/tmp/d1-candidate142-binding204');S=N/'source204'
subprocess.run(['gofmt','-w',str(S/'v2/internal/bap/visual_candidate_test.go')],check=True)
old=json.loads((O/'input200.json').read_text());m=S/'v2/internal/bap/visual_semantics_probe_fixture.go';s=m.read_text();assert s.count(old['source_digest'])==1;m.write_text(s.replace(old['source_digest'],'SOURCE_DIGEST_PLACEHOLDER'))
paths=sorted(row['path'] for row in old['files'])
def files():return [dict(path=p,bytes=(S/p).stat().st_size,sha256=hashlib.sha256((S/p).read_bytes()).hexdigest()) for p in paths]
normalized=files();digest=hashlib.sha256(json.dumps(normalized,sort_keys=True,separators=(',',':')).encode()).hexdigest();m.write_text(m.read_text().replace('SOURCE_DIGEST_PLACEHOLDER',digest))
manifest=dict(source=str(S),source_digest=digest,digest_rule=old['digest_rule'],base=str(O/'source200'),files=files(),normalized=normalized)
(N/'input204.json').write_text(json.dumps(manifest,indent=2)+'\n')
env=dict(os.environ,GOMAXPROCS='2',CANDIDATE007_FIXTURE_DB='/tmp/d1-crota-candidate003/source-cursor.sqlite',CANDIDATE142_DEPLOYMENT=str(N/'deployment199.json'))
results=[]
for label,cmd in [('focused204',['go','test','-p','2','-count=1','-v','-run','^TestCandidate(007|142)','./v2/internal/bap']),('race204',['go','test','-race','-p','2','-count=1','-run','^TestCandidate(007|142)','./v2/internal/bap']),('staticcheck204',['go','run','-p','2','honnef.co/go/tools/cmd/staticcheck@v0.8.1','./v2/internal/bap']),('build204',['go','build','-p','2','-o',str(N/'server204'),'./v2/cmd/d1-v2-server'])]:
 t=time.time();p=subprocess.run(cmd,cwd=S,env=env,capture_output=True,text=True);log=p.stdout+p.stderr;(N/(label+'.log')).write_text(log)
 r=dict(label=label,argv=cmd,exit=p.returncode,seconds=time.time()-t,log_sha256=hashlib.sha256(log.encode()).hexdigest());results.append(r);(N/'results204.json').write_text(json.dumps(results,indent=2)+'\n');print(json.dumps(r),flush=True)
 if p.returncode:raise RuntimeError(label+' failed: '+log[-1500:])
x=dict(status='PASS',source=str(S),source_digest=digest,binary_sha256=hashlib.sha256((N/'server204').read_bytes()).hexdigest(),manifest_sha256=hashlib.sha256((N/'input204.json').read_bytes()).hexdigest(),results=results,preimage_scope_refusal=str(O/'preimage199.log'),supersedes_test='200 map-key JSON serialization control corrected to stable string-key authority snapshot; private binding fix unchanged')
(N/'build-receipt204.json').write_text(json.dumps(x,indent=2)+'\n');print(json.dumps(x),flush=True)
