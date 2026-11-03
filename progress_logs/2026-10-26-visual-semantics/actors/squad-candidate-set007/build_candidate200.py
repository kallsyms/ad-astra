import hashlib,json,os,shutil,subprocess,time
from pathlib import Path
BASE=Path('/tmp/d1-crota-candidate003');OUT=Path('/tmp/d1-candidate142-binding200');SRC=OUT/'source200'
OUT.mkdir(exist_ok=False);shutil.copytree(BASE/'plain011',SRC)
# The actual stopped deployment contract is an independent input.
deployment=json.loads((OUT/'deployment199.json').read_text()) if (OUT/'deployment199.json').exists() else json.loads(Path('/tmp/d1-candidate142-deployment199.json').read_text())
(OUT/'deployment199.json').write_text(json.dumps(deployment,indent=2)+'\n')
test=SRC/'v2/internal/bap/visual_candidate_test.go';test.write_text(test.read_text().replace('172.30.254.20','172.30.185.20'))
addition=r'''
func TestCandidate142ActualDeployedScope(t *testing.T) {
    blob, err := os.ReadFile(os.Getenv("CANDIDATE142_DEPLOYMENT"))
    if err != nil { t.Fatal(err) }
    var deployed struct {
        ClientIP string `json:"client_ip"`
        Subnet string `json:"subnet"`
        Bindings map[string]string `json:"bindings"`
        AccountKey string `json:"account_key"`
        CharacterKey string `json:"character_key"`
    }
    if err := json.Unmarshal(blob, &deployed); err != nil { t.Fatal(err) }
    if deployed.ClientIP != "172.30.185.20" || deployed.Subnet != "172.30.185.0/24" ||
       deployed.AccountKey != "400000001abad13f" || deployed.CharacterKey != "2000000021f35ec8" {
        t.Fatal("actual stopped deployment identity/subnet differs")
    }
    session, writer := candidateAdmitted(t)
    if connectionHost(session.remote) != deployed.ClientIP || !reflect.DeepEqual(session.server.LocalAccountBindings, deployed.Bindings) {
        t.Fatal("test admission does not use the actual deployed binding")
    }
    core := session.selectedCore
    session.mu.Lock()
    defer session.mu.Unlock()
    if _, err := squadAssignmentScope(session, core); err != nil { t.Fatal("full admitted source scope refused", err) }
    before, err := json.Marshal(core.MissionAuthority)
    if err != nil { t.Fatal(err) }
    writer.mu.Lock(); countBefore := len(writer.batches); writer.mu.Unlock()
    originalRemote, originalBindings := session.remote, session.server.LocalAccountBindings
    for _, name := range []string{"old-host", "old-map", "extra-map", "authenticated"} {
        session.remote, session.server.LocalAccountBindings, session.authenticatedAccountID = originalRemote, originalBindings, ""
        switch name {
        case "old-host": session.remote = "172.30.254.20:10001"
        case "old-map": session.server.LocalAccountBindings = map[string]string{"172.30.254.20":"pair-leader"}
        case "extra-map": session.server.LocalAccountBindings = map[string]string{"172.30.185.20":"pair-leader", "172.30.185.21":"other"}
        case "authenticated": session.authenticatedAccountID = "other"
        }
        if _, err := squadAssignmentScope(session, core); err == nil { t.Fatal("foreign deployment accepted", name) }
    }
    session.remote, session.server.LocalAccountBindings, session.authenticatedAccountID = originalRemote, originalBindings, ""
    after, err := json.Marshal(core.MissionAuthority)
    if err != nil || !bytes.Equal(before, after) { t.Fatal("scope reads changed authority", err) }
    writer.mu.Lock(); countAfter := len(writer.batches); writer.mu.Unlock()
    if countBefore != countAfter { t.Fatal("scope-only control wrote a publication") }
}
'''
# Test schema is independent deployed host configuration; native GUIDs are not invented.
test.write_text(test.read_text()+addition)
subprocess.run(['gofmt','-w',str(test)],check=True)
env=dict(os.environ,GOMAXPROCS='2',CANDIDATE007_FIXTURE_DB=str(BASE/'source-cursor.sqlite'),CANDIDATE142_DEPLOYMENT=str(OUT/'deployment199.json'))
results=[]
def run(label,argv,expected=0):
 t=time.time();p=subprocess.run(argv,cwd=SRC,env=env,capture_output=True,text=True);log=p.stdout+p.stderr;(OUT/(label+'.log')).write_text(log)
 record=dict(label=label,argv=argv,exit=p.returncode,seconds=time.time()-t,log_sha256=hashlib.sha256(log.encode()).hexdigest());results.append(record)
 (OUT/'results200.json').write_text(json.dumps(results,indent=2)+'\n');print(json.dumps(record),flush=True)
 if (expected==0 and p.returncode) or (expected!=0 and not p.returncode): raise RuntimeError('unexpected validation outcome: '+label)
 return log
old=run('preimage199',['go','test','-p','2','-count=1','-run','^TestCandidate142ActualDeployedScope$','./v2/internal/bap'],expected=1)
if 'private candidate scope refused' not in old: raise RuntimeError('preimage did not reproduce exact source scope refusal')
source=SRC/'v2/internal/bap/visual_candidate.go';original=source.read_text();assert original.count('172.30.254.20')==2
source.write_text(original.replace('172.30.254.20','172.30.185.20'))
subprocess.run(['gofmt','-w',str(source)],check=True)
meta=SRC/'v2/internal/bap/visual_semantics_probe_fixture.go';s=meta.read_text();old_digest='1f528c9e5f7f369cf5afd32b7957c1a28c2a466dd04416604985745b403b77f2';assert s.count(old_digest)==1
meta.write_text(s.replace(old_digest,'SOURCE_DIGEST_PLACEHOLDER'))
base_manifest=json.loads((BASE/'input011.json').read_text());paths=[row['path'] for row in base_manifest['files']]
rows=[dict(path=name,bytes=(SRC/name).stat().st_size,sha256=hashlib.sha256((SRC/name).read_bytes()).hexdigest()) for name in sorted(paths)]
digest=hashlib.sha256(json.dumps(rows,sort_keys=True,separators=(',',':')).encode()).hexdigest();meta.write_text(meta.read_text().replace('SOURCE_DIGEST_PLACEHOLDER',digest))
rows=[dict(path=name,bytes=(SRC/name).stat().st_size,sha256=hashlib.sha256((SRC/name).read_bytes()).hexdigest()) for name in sorted(paths)]
manifest=dict(source=str(SRC),source_digest=digest,base=str(BASE/'plain011'),digest_rule='SHA256 sorted compact canonical path/size/SHA256 list with SOURCE_DIGEST_PLACEHOLDER before sole metadata substitution',files=rows)
(OUT/'input200.json').write_text(json.dumps(manifest,indent=2)+'\n')
run('focused200',['go','test','-p','2','-count=1','-v','-run','^TestCandidate(007|142)','./v2/internal/bap'])
run('race200',['go','test','-race','-p','2','-count=1','-run','^TestCandidate(007|142)','./v2/internal/bap'])
run('staticcheck200',['go','run','-p','2','honnef.co/go/tools/cmd/staticcheck@v0.8.1','./v2/internal/bap'])
run('build200',['go','build','-p','2','-o',str(OUT/'server200'),'./v2/cmd/d1-v2-server'])
receipt=dict(status='PASS',source_digest=digest,source=str(SRC),binary_sha256=hashlib.sha256((OUT/'server200').read_bytes()).hexdigest(),manifest_sha256=hashlib.sha256((OUT/'input200.json').read_bytes()).hexdigest(),results=results)
(OUT/'build-receipt200.json').write_text(json.dumps(receipt,indent=2)+'\n');print(json.dumps(receipt),flush=True)
