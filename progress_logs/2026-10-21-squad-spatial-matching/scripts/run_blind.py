"""Bounded Sol-only matching trial with native squad placement evidence."""
from pathlib import Path
import gzip,hashlib,json,os,shutil,signal,subprocess,threading,time
ROOT=Path(__file__).resolve().parent/'blind-preparation'
JOB=Path('/private/tmp/d1-squad-spatial-blind-20261021')
CODEX='/opt/homebrew/lib/node_modules/@openai/codex/node_modules/@openai/codex-darwin-arm64/vendor/aarch64-apple-darwin/bin/codex'
PROMPT="Match the retail video's two circular troop-entry portal episodes to anonymous static portal candidates P or Q. This is a blinded offline spatial check, NOT a wave-order puzzle. No squad names or activation assumptions are supplied. Do not use the web, prior outputs or files outside this workspace.\n\nSource frames have source-second timestamps in a 26-pixel external top strip; gameplay is 640x360. Episode A is around 568-603; episode B around 626-642. Compare the wider views as well as the openings. Four render attachments show two proposed views of each candidate: P1/P2 and Q1/Q2. native-brief.json gives world centers. Their poses are hypotheses, not registered cameras. Surfaces are partial physics, no textures/dynamic doors; some props may have different collision/render shape. IMPORTANT: identify at least two distinguishing surrounding landmarks or spatial relationships, not just a circular rim. Check rock enclosure, elevated ramp/platform, pillar base, equipment layout and height. State which absences are due to occlusion versus actually contradictory. No narrative-wave-order reasoning is admissible.\n\nYou may use at most THREE focused source/tool calls, but do not render more images for this check. Return ONLY JSON <=1000 words with keys: associations (episode, chosen_portal P/Q/unknown, supporting_landmarks with frame numbers and render names, counterevidence, confidence), camera_registration (accepted boolean, reason), causal_observations (observable sequence only; do not infer fixed timers, full clears or that door opening creates enemies), next_spatial_check. If evidence fails distinguish repeated doors, leave unknown. Player XYZ is unknown. No audio is supplied."

def main():
 if JOB.exists():raise RuntimeError('preserve prior job')
 JOB.mkdir();(JOB/'frames').mkdir();(JOB/'scratch').mkdir();(JOB/'renders').mkdir()
 images=[]
 seconds=[568,574,583,590,591,594,597,600,603,620,624,626,627,628,630,632,636,639,642]
 for second in seconds:
  found=list(Path('/private/tmp/d1-model-video-20261021/assets/spire').glob(f'chunk-*/frames/{second:04}.jpg'))
  target=JOB/'frames'/f'{second:04}.jpg';os.link(found[0],target);images.append(target)
 for name in ('native-brief.json',):
  shutil.copy2(ROOT/name,JOB/name)
 for name in ['P1','P2','Q1','Q2']:
  for ext in ('png','json'):shutil.copy2(ROOT/'renders'/f'{name}.{ext}',JOB/'renders'/f'{name}.{ext}')
  images.append(JOB/'renders'/f'{name}.png')
 previous=ROOT.parents[1]/'20261021-spawn-camera'
 shutil.copy2(previous/'camera_probe.py',JOB/'camera_probe.py')
 for ext in ('npz','json'):os.link(ROOT.parent/'assets'/f'room.{ext}',JOB/f'room.{ext}')
 (JOB/'TASK.md').write_text(PROMPT)
 hashes={str(p.relative_to(JOB)):hashlib.sha256(p.read_bytes()).hexdigest() for p in JOB.rglob('*') if p.is_file()}
 (JOB/'input-hashes.json').write_text(json.dumps(hashes,indent=2)+'\n')
 rules=['(version 1)','(allow default)']
 for path in ['/Users/nickgregory/dev/d1','/Users/nickgregory/.ssh','/private/tmp/d1-model-video-20261021','/private/tmp/d1-spawn-camera-20261021','/private/tmp/d1-squad-spatial-20261021','/private/tmp/d1-argon-baseline-20261018','/private/tmp/d1-flash-narrative-20261018']:
  rules.append(f'(deny file-read* file-write* (subpath "{path}"))')
 rules.append('(deny file-read-data (subpath "/Users/nickgregory/.codex/sessions"))')
 for name in hashes:rules.append(f'(deny file-write* (literal "{JOB/name}"))')
 rules.append(f'(deny file-write* (literal "{JOB/"input-hashes.json"}"))')
 profile=ROOT/'trial.sb';profile.write_text('\n'.join(rules)+'\n')
 log=ROOT/'trial';log.mkdir()
 command=['sandbox-exec','-f',str(profile),CODEX,'exec','--ignore-user-config','--ignore-rules','--ephemeral','--skip-git-repo-check','--dangerously-bypass-approvals-and-sandbox','-C',str(JOB),'-m','gpt-6.1-sol','-c','model_reasoning_effort="medium"','-c','project_doc_max_bytes=0','--json','-o',str(JOB/'final.txt'),'-i',','.join(map(str,images)),'-']
 (log/'launch.json').write_text(json.dumps(dict(model='gpt-6.1-sol',effort='medium',command=command,image_attachments=len(images),frame_seconds=seconds,prompt_sha256=hashlib.sha256(PROMPT.encode()).hexdigest()),indent=2)+'\n')
 env=os.environ.copy()
 for k in ('CODEX_SESSION_ID','CODEX_THREAD_ID','CODEX_TOOL_CALL_ID'):env.pop(k,None)
 started=time.monotonic()
 with (JOB/'TASK.md').open() as stdin,(log/'stderr.log').open('w') as stderr,gzip.open(log/'events.jsonl.gz','wt') as output:
  proc=subprocess.Popen(command,cwd=JOB,env=env,stdin=stdin,stdout=subprocess.PIPE,stderr=stderr,text=True,start_new_session=True)
  (log/'pid').write_text(str(proc.pid))
  def drain():
   for line in proc.stdout:output.write(line);output.flush()
  reader=threading.Thread(target=drain,daemon=True);reader.start()
  try:code=proc.wait(timeout=600)
  except subprocess.TimeoutExpired:
   os.killpg(proc.pid,signal.SIGTERM)
   try:proc.wait(timeout=10)
   except subprocess.TimeoutExpired:os.killpg(proc.pid,signal.SIGKILL);proc.wait()
   code='timeout'
  reader.join(timeout=10)
 receipt=dict(exit_code=code,seconds=round(time.monotonic()-started,2),valid=False)
 if code==0:
  try:
   answer=json.loads((JOB/'final.txt').read_text());assert all(k in answer for k in ('associations','camera_registration','causal_observations','next_spatial_check'))
   (log/'answer.json').write_text(json.dumps(answer,indent=2)+'\n');receipt['valid']=True
  except (ValueError,OSError,AssertionError) as error:receipt['error']=str(error)
 (log/'receipt.json').write_text(json.dumps(receipt,indent=2)+'\n');print(json.dumps(receipt),flush=True)
if __name__=='__main__':main()
