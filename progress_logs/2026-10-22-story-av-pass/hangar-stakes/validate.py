import collections, gzip, hashlib, json, os, pathlib, subprocess, time
root = pathlib.Path('/tmp/d1-story-av-20261022/hangar-stakes')
source = root / 'source'
env = dict(os.environ, GOMAXPROCS='4', GOCACHE='/home/nickgregory/.cache/go-build', GOTMPDIR=str(root/'go-tmp'))

def digest(data): return hashlib.sha256(data).hexdigest()
def manifest():
    return [{'path': str(p.relative_to(source)), 'bytes': p.stat().st_size, 'sha256': digest(p.read_bytes())} for p in sorted(source.rglob('*')) if p.is_file()]
def save(name, obj): (root/name).write_text(json.dumps(obj, indent=2)+'\n')
def run(name, command):
    start = time.time()
    with (root/(name+'.jsonl')).open('wb') as output:
        result = subprocess.run(command, cwd=source, env=env, stdout=output, stderr=subprocess.STDOUT)
    rows=[]
    if command[0:2]==['go','test']:
        for line in (root/(name+'.jsonl')).read_text().splitlines():
            try: rows.append(json.loads(line))
            except json.JSONDecodeError: pass
    return {'command':command,'exit_code':result.returncode,'elapsed_seconds':time.time()-start,'passes':[r['Test'] for r in rows if r.get('Action')=='pass' and r.get('Test')], 'failures':[r.get('Test','PACKAGE') for r in rows if r.get('Action')=='fail']}

before = manifest()
with gzip.open(root/'tested-source-manifest.json.gz','wt') as f: json.dump({'files':before},f,indent=2)
validation = {'source_base':'/tmp/d1-story-av-20261022/integration-25/source','source_files':len(before),'source_unchanged':False,'checks':[],'controls':[]}
save('validation.json',validation)
regex='Test(HangarStakes|MissionCinematic|NativeCinematicResult|ScriptedDestinationCaptured|ActivityReconnect|MissionReconnect|Awoken|HeroReturn)'
validation['checks'].append(run('final-focused-tests',['go','test','-json','./v2/internal/bap','-run',regex,'-count=1']))
save('validation.json',validation)
assert validation['checks'][-1]['exit_code']==0, validation['checks'][-1]
assert manifest()==before, 'source changed during focused tests'
path=source/'v2/internal/bap/story_generation.go'
original=path.read_bytes()
text=original.decode()
start=text.index('\tif movie := a.cinematic; movie != nil && !movie.completed && movie.core != core &&')
end=text.index('\tif err := a.observeMissionCinematic',start)
mutations=[('remove-cinematic-readmission-prepass',text[:start]+text[end:]),('remove-admission-occurrence',text.replace('\tstage += "/" + admissionID','\t_ = admissionID',1))]
for name, mutant in mutations:
    try:
        path.write_text(mutant)
        result=run(name,['go','test','-json','./v2/internal/bap','-run','TestMissionCinematicReadmissionThroughRepeatedC03','-count=1'])
        result['mutated_source_sha256']=digest(mutant.encode())
        result['expected_rejection']=result['exit_code']!=0 and len([x for x in result['failures'] if '/' in x])==2
        validation['controls'].append(result)
        save('validation.json',validation)
        assert result['expected_rejection'],result
    finally:
        path.write_bytes(original)
    assert manifest()==before,'control did not restore exact source'
validation['checks'].append(run('server-build',['go','build','-o',str(root/'d1-v2-server'),'./v2/cmd/d1-v2-server']))
assert validation['checks'][-1]['exit_code']==0
validation['source_unchanged']=manifest()==before
save('validation.json',validation)
assert validation['source_unchanged']
print(json.dumps({'status':'PASS','source_files':len(before),'passes':len(validation['checks'][0]['passes']),'top_level':sum('/' not in x for x in validation['checks'][0]['passes']),'controls':len(validation['controls'])}))
