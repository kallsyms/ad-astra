"""Bounded Sol-only matching trial with native squad placement evidence."""
from pathlib import Path
import gzip,hashlib,json,os,shutil,signal,subprocess,threading,time
ROOT=Path(__file__).resolve().parent
JOB=Path('/private/tmp/d1-squad-spatial-20261021')
CODEX='/opt/homebrew/lib/node_modules/@openai/codex/node_modules/@openai/codex-darwin-arm64/vendor/aarch64-apple-darwin/bin/codex'
PROMPT='''Analyze the attached retail Garden's Spire frames (source seconds 530–675) and native squad placement evidence to match enemy arrival groups to authored squads and hypothesize what triggers each arrival. This is offline research only. No game, server code, capture ground truth, internet or prior model answers are available. Use only this workspace.

The 26px top timestamp strip is external; gameplay below is 640x360. Sparse frames are every 2 seconds, plus denser samples around hatch transitions. No audio supplied. Native-brief.json provides recovered squad member alternatives and WORLD placement sources, separate from zero member-local transforms. Array categories do not prove spawned counts. Labels supported only by native actor names or matching name hashes are identified as such. Other squads may exist. Renders are four unregistered guesses aimed toward the authored wave2/3 placement regions. Shaded partial physics lacks dynamic door leaves, textures and some scenery. Static opening rims may nevertheless be useful. Labels/source coordinates are hypotheses, not camera registration. Spatial-overview.png shows the separated placement regions; unit XYZ is never inferred solely from a picture.

First inspect the frames and native brief. Compare visible composition and order, doorway shape, neighboring rock, pillars, ramps and equipment to proposed renders. Distinguish possible region/portal matches from a solved camera. Compare the two hatch episodes: are they likely the same door, or different entrances? Look for non-door landmarks to discriminate repeated circular geometry. Optionally render at most TWO refined camera proposals with camera_probe.py using uv run --offline --with numpy --with pillow --with scipy python camera_probe.py render --scene room.npz --camera scratch/pose.json --output scratch/probe (tool docs in its header); no more than FIVE focused tool calls total. Never edit input assets. Write only scratch and final.txt. If tool refinement is unproductive, give a final bounded answer.

For each arrival, provide native squad alternatives with support and counterevidence, observed arrival window and last observed prior death; whole-group-clear remains unknown unless supported. Explain candidate event gates: prior full clear versus partial kill threshold versus fixed timer versus proximity/arming. A door opening may be a local response to approaching units, not the cause of spawning. Native names and chronological correlation are not a recovered predicate. Keep earliest creation unknown when off camera. Specify the next observation or static dependency that would actually discriminate causes. Do not invent exact delay constants or assign group identity merely from wave order.

Return only JSON, no more than 1500 words, with keys: matches (list of observation window, native candidates, spatial evidence, composition evidence, counterevidence, confidence), portal_comparison (same/different/unresolved with evidence), camera_review (pose, anchors, mismatches, accepted_registration boolean), causal_hypotheses (effect, candidate causes, timing evidence, unresolved alternatives, discriminating check), and next_steps. Cite source seconds and exact native controllers. Player XYZ must remain unknown without multiple validated correspondences. This is a single new evidence-rich condition, not a scored comparison; be candid about limits.
'''

def main():
 if JOB.exists():raise RuntimeError('preserve prior job')
 JOB.mkdir();(JOB/'frames').mkdir();(JOB/'scratch').mkdir();(JOB/'renders').mkdir()
 images=[]
 seconds=sorted(set(range(530,676,2))|{531,541,561,579,589,591,595,597,601,603,617,619,623,625,627,629,631,635,647,671,673,675})
 for second in seconds:
  found=list(Path('/private/tmp/d1-model-video-20261021/assets/spire').glob(f'chunk-*/frames/{second:04}.jpg'))
  target=JOB/'frames'/f'{second:04}.jpg';os.link(found[0],target);images.append(target)
 for name in ('native-brief.json','spatial-overview.png'):
  shutil.copy2(ROOT/name,JOB/name)
 images.append(JOB/'spatial-overview.png')
 for name in ['wave2-near','wave2-front','wave3-near','wave3-front']:
  for ext in ('png','json'):shutil.copy2(ROOT/'renders'/f'{name}.{ext}',JOB/'renders'/f'{name}.{ext}')
  images.append(JOB/'renders'/f'{name}.png')
 previous=ROOT.parent/'20261021-spawn-camera'
 shutil.copy2(previous/'camera_probe.py',JOB/'camera_probe.py')
 for ext in ('npz','json'):os.link(previous/'assets'/f'room.{ext}',JOB/f'room.{ext}')
 (JOB/'TASK.md').write_text(PROMPT)
 hashes={str(p.relative_to(JOB)):hashlib.sha256(p.read_bytes()).hexdigest() for p in JOB.rglob('*') if p.is_file()}
 (JOB/'input-hashes.json').write_text(json.dumps(hashes,indent=2)+'\n')
 rules=['(version 1)','(allow default)']
 for path in ['/Users/nickgregory/dev/d1','/Users/nickgregory/.ssh','/private/tmp/d1-model-video-20261021','/private/tmp/d1-spawn-camera-20261021','/private/tmp/d1-argon-baseline-20261018','/private/tmp/d1-flash-narrative-20261018']:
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
   answer=json.loads((JOB/'final.txt').read_text());assert all(k in answer for k in ('matches','portal_comparison','camera_review','causal_hypotheses','next_steps'))
   (log/'answer.json').write_text(json.dumps(answer,indent=2)+'\n');receipt['valid']=True
  except (ValueError,OSError,AssertionError) as error:receipt['error']=str(error)
 (log/'receipt.json').write_text(json.dumps(receipt,indent=2)+'\n');print(json.dumps(receipt),flush=True)
if __name__=='__main__':main()
