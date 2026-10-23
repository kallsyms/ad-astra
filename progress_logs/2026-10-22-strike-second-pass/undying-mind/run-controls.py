from pathlib import Path
import subprocess,os,hashlib,json
root=Path('/tmp/d1-strike-second-pass-20261022/undying-mind/source');out=Path('/mnt/nas/srv/tmp/d1-strike-second-pass-20261022/assets/undying-mind');env=dict(os.environ,GOMAXPROCS='2',GOTMPDIR='/tmp/d1-strike-second-pass-20261022/undying-mind/go-tmp',GOCACHE='/home/nickgregory/.cache/go-build');rows=[]
def run(name,path,mutate,pattern,expected):
 p=root/path;before=p.read_bytes();changed=mutate(before.decode()).encode()
 if before==changed:raise ValueError('mutation did not change '+name)
 try:
  p.write_bytes(changed)
  command=['go','test','./v2/internal/bap','-run',pattern,'-count=1','-v'];result=subprocess.run(command,cwd=root,env=env,text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT);(out/(name+'.log')).write_text(result.stdout)
  if result.returncode==0 or expected not in result.stdout:raise ValueError('control failed wrong boundary '+name+'\n'+result.stdout[-5000:])
  rows.append(dict(name=name,source=str(path),candidate_sha256=hashlib.sha256(before).hexdigest(),control_sha256=hashlib.sha256(changed).hexdigest(),command=command,status='expected invariant failure',expected=expected,exit_code=result.returncode))
 finally:
  p.write_bytes(before)
  if hashlib.sha256(p.read_bytes()).digest()!=hashlib.sha256(before).digest():raise ValueError('exact restore failed '+name)
 print(name,'expected failure, exact candidate restored',flush=True)
old_guard='''	if _, pending := state["checkpointTarget"].(map[string]any); state["interrupted"] == true && pending {
		return nil
	}
'''
run('old-pending-projection',Path('v2/internal/bap/undying_mind.go'),lambda s:s.replace(old_guard,''),'^TestUndyingMindSecondPassModernProposalCancellationKeepsWriterAge$','actual writer changed ascent during cancellable proposal')
run('removed-committed-stop',Path('v2/internal/game/scripts/undying_mind.js'),lambda s:s.replace('        if (!policy.taken) effect("music-stop");\n',''),'^(TestUndyingMindSecondPassCommittedRetryOrdersStopBeforeFreshStart|TestUndyingMindAudioFullRuntime)$','committed retry lacked ordered stop and fresh age')
run('wrong-boss-empty-choice',Path('v2/internal/bap/undying_mind.go'),lambda s:s.replace('"seq_mars_portal3_cue2", boss, 2','"seq_mars_portal3_cue2", boss, 1'),'^(TestUndyingMindMusicRequiresEarnedAscentAndBothBossPrerequisites|TestUndyingMindAudioFullRuntime)$','earned phase lost music selection/stop policy')
(out/'controls.json').write_text(json.dumps({'format_version':1,'controls':rows,'restoration':'Exact bytes restored in finally after every isolated mutation; final focused build follows separately'},indent=2)+'\n')
