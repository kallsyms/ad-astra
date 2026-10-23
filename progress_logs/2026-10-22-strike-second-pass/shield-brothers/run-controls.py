from pathlib import Path
import os,subprocess,hashlib,json
root=Path('/tmp/d1-strike-second-pass-20261022/shield-brothers/source')
base=Path('/tmp/d1-story-av-20261022/integration-final/source')
out=Path('/mnt/nas/srv/tmp/d1-strike-second-pass-20261022/assets/shield-brothers')
env=dict(os.environ,GOMAXPROCS='2',GOTMPDIR='/tmp/d1-strike-second-pass-20261022/shield-brothers/go-tmp',GOCACHE='/home/nickgregory/.cache/go-build')
rows=[]
def run(name,path,mutate,package,pattern,expected):
 p=root/path;before=p.read_bytes();candidate=mutate(before.decode()).encode()
 if before==candidate:raise ValueError('mutation did not change '+name)
 try:
  p.write_bytes(candidate)
  command=['go','test',package,'-run',pattern,'-count=1','-v']
  result=subprocess.run(command,cwd=root,env=env,text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
  (out/(name+'.log')).write_text(result.stdout)
  if result.returncode==0 or expected not in result.stdout:raise ValueError('control did not fail expected invariant '+name+'\n'+result.stdout[-5000:])
  rows.append(dict(name=name,command=command,status='expected failure',expected=expected,exit_code=result.returncode,source=str(path),candidate_sha256=hashlib.sha256(before).hexdigest(),control_sha256=hashlib.sha256(candidate).hexdigest()))
 finally:
  p.write_bytes(before)
  if hashlib.sha256(p.read_bytes()).digest()!=hashlib.sha256(before).digest():raise ValueError('restore failed '+name)
 print(name,'expected failure, exact candidate restored',flush=True)
old_retry='''                if (musicEnabled) {
                    // The committed checkpoint inserts at the earned tank
                    // phase, so it also restores that encounter selection.
                    ctx.state.tankMusicArmed = true;
                    sceneMusic(false);
                }
'''
run('old-checkpoint-f11',Path('v2/internal/game/scripts/shield_brothers.js'),lambda s:s.replace(old_retry,''), './v2/internal/game','^TestShieldBrothersMusicRequiresFirstRevealAndRestoresEarnedTankRetry$','earned tank checkpoint did not restore')
run('old-support-restart',Path('v2/internal/bap/shield_brothers_population.go'),lambda s:(base/'v2/internal/bap/shield_brothers_population.go').read_text(),'./v2/internal/bap','^TestShieldBrothers(SecondPassSupportSurvivorsKeepPublishedLives|AudioRuntimeDriver)$','ordinary arena return recreated living support')
def swap(s):
 s=s.replace('case "melee":\n\t\tmask = 128','case "melee":\n\t\tmask = 512')
 return s.replace('case "mortar":\n\t\tmask = 512','case "mortar":\n\t\tmask = 128')
run('misordered-brother-f11',Path('v2/internal/bap/shield_brothers.go'),swap,'./v2/internal/bap','^TestShieldBrothers(MusicRegisteredEarnedStagesAndWire|AudioRuntimeDriver)$','wrong retained music selection')
(out/'controls.json').write_text(json.dumps({'format_version':1,'controls':rows,'restoration':'Each mutation restored exact pre-control bytes in finally; final focused/build runs are separate'},indent=2)+'\n')
