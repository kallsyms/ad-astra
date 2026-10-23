#!/usr/bin/env python3
"""Execute a narrow successor batch without changing the accepted evidence."""
import hashlib,json,os
from pathlib import Path
import subprocess

kind='will-of-crota'
source=Path('/tmp/d1-strike-second-pass-20261022')/kind/'source'
out=Path('/mnt/nas/srv/tmp/d1-strike-second-pass-20261022/assets')/kind/'passive-integration'
out.mkdir(exist_ok=True)
env=dict(os.environ,GOMAXPROCS='2',GOTMPDIR=str(source.parent/'go-tmp'),GOCACHE='/home/nickgregory/.cache/go-build')
results=[]
def run(label,command,expected):
    with (out/(label+'.log')).open('wb') as handle:
        result=subprocess.run(command,cwd=source,env=env,stdout=handle,stderr=subprocess.STDOUT)
    row=dict(label=label,command=command,returncode=result.returncode,expected_returncode=expected,log=label+'.log')
    results.append(row)
    print(json.dumps(row),flush=True)
    return result.returncode==expected
regex='Will|AuthoredStrikePassiveActorAvailability|OrdinaryStrikePresentationSourceAndColdRegistration|AuthoredStrikeCheckpointScenesMatchAdapter|MissionCinematicReadmission|MissionPlayer'
ok=run('candidate-checks',['go','test','./v2/internal/bap','./v2/internal/game','-run',regex,'-count=1','-v'],0)
script=source/'v2/internal/game/scripts/will_of_crota.js'
final=script.read_bytes()
needle=b'        var proof = AuthoredStrikeCommon.unavailableActorRecovery'
mutation=final.replace(needle,b'        if (ctx.state.finalRecovery && ctx.state.finalRecovery.issued) return;\n'+needle,1)
assert mutation!=final
try:
    script.write_bytes(mutation)
    ok=run('old-issued-guard-control',['go','test','./v2/internal/bap','-run','^TestWillPassiveAvailabilityFirstHeldGetterAndNewPublishedLife$','-count=1','-v'],1) and ok
finally:
    script.write_bytes(final)
assert script.read_bytes()==final
ok=run('production-build',['go','build','-o',str(out/'d1-v2-server'),'./v2/cmd/d1-v2-server'],0) and ok
paths=['v2/internal/bap/will_of_crota.go','v2/internal/bap/will_of_crota_recovery.go','v2/internal/game/scripts/will_of_crota.js','v2/internal/bap/will_of_crota_passive_availability_test.go']
receipt=dict(kind=kind,results=results,old_issued_guard_sha256=hashlib.sha256(mutation).hexdigest(),restored_candidate=True,
             owned_source_pins={p:dict(sha256=hashlib.sha256((source/p).read_bytes()).hexdigest(),bytes=(source/p).stat().st_size) for p in paths},
             production_binary_sha256=hashlib.sha256((out/'d1-v2-server').read_bytes()).hexdigest() if (out/'d1-v2-server').exists() else None)
(out/'validation.json').write_text(json.dumps(receipt,indent=2)+'\n')
print(json.dumps(receipt),flush=True)
if not ok:raise SystemExit(1)
