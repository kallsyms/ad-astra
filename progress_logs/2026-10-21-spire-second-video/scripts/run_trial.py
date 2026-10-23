"""Bounded, isolated Sol video annotation; keep prior hypotheses out of observation jobs."""
from pathlib import Path
import argparse,gzip,hashlib,json,os,queue,shutil,signal,subprocess,threading,time
ROOT=Path(__file__).resolve().parent
CODEX='/opt/homebrew/lib/node_modules/@openai/codex/node_modules/@openai/codex-darwin-arm64/vendor/aarch64-apple-darwin/bin/codex'
def main():
 p=argparse.ArgumentParser();p.add_argument('label');p.add_argument('prompt');p.add_argument('--seconds',required=True);p.add_argument('--extra',nargs='*',default=[]);args=p.parse_args()
 job=Path('/private/tmp')/f'd1-spire-second-{args.label}-20261021';job.mkdir();(job/'frames').mkdir()
 images=[]
 seconds=json.loads(args.seconds)
 for sec in seconds:
  target=job/'frames'/f'{sec:04}.jpg';os.link(ROOT/'frames'/target.name,target);images.append(target)
 for path in args.extra:
  path=Path(path);dest=job/path.name;shutil.copy2(path,dest)
  if path.suffix.lower() in ('.png','.jpg'):images.append(dest)
 prompt=Path(args.prompt).read_text();(job/'TASK.md').write_text(prompt)
 hashes={str(f.relative_to(job)):hashlib.sha256(f.read_bytes()).hexdigest() for f in job.rglob('*') if f.is_file()}
 (job/'input-hashes.json').write_text(json.dumps(hashes,indent=2)+'\n')
 log=ROOT/args.label;log.mkdir()
 rules=['(version 1)','(allow default)']
 blocked=['/Users/nickgregory/dev/d1','/Users/nickgregory/.ssh','/private/tmp/d1-model-video-20261021','/private/tmp/d1-spawn-camera-20261021','/private/tmp/d1-squad-spatial-20261021','/private/tmp/d1-squad-spatial-blind-20261021']
 blocked += [str(x) for x in Path('/private/tmp').glob('d1-spire-second-*-20261021') if x!=job]
 for path in blocked:rules.append(f'(deny file-read* file-write* (subpath "{path}"))')
 rules.append('(deny file-read-data (subpath "/Users/nickgregory/.codex/sessions"))')
 for name in list(hashes)+['input-hashes.json']:rules.append(f'(deny file-write* (literal "{job/name}"))')
 profile=log/'trial.sb';profile.write_text('\n'.join(rules)+'\n')
 cmd=['sandbox-exec','-f',str(profile),CODEX,'exec','--ignore-user-config','--ignore-rules','--ephemeral','--skip-git-repo-check','--dangerously-bypass-approvals-and-sandbox','-C',str(job),'-m','gpt-6.1-sol','-c','model_reasoning_effort="high"','-c','project_doc_max_bytes=0','--json','-o',str(job/'final.txt'),'-i',','.join(map(str,images)),'-']
 (log/'launch.json').write_text(json.dumps(dict(model='gpt-6.1-sol',effort='high',command=cmd,seconds=seconds,image_count=len(images)),indent=2)+'\n')
 env=os.environ.copy()
 for key in ('CODEX_SESSION_ID','CODEX_THREAD_ID','CODEX_TOOL_CALL_ID'):env.pop(key,None)
 errors=queue.Queue();started=time.monotonic();failure=None
 with (job/'TASK.md').open() as inp,(log/'stderr.log').open('w') as err,gzip.open(log/'events.jsonl.gz','wt') as out:
  proc=subprocess.Popen(cmd,cwd=job,env=env,stdin=inp,stdout=subprocess.PIPE,stderr=err,text=True,start_new_session=True)
  (log/'pid').write_text(str(proc.pid))
  def drain():
   try:
    for line in proc.stdout:out.write(line);out.flush()
   except Exception as exc:errors.put(repr(exc))
  reader=threading.Thread(target=drain,daemon=True);reader.start()
  while proc.poll() is None:
   try:failure=errors.get_nowait()
   except queue.Empty:pass
   if time.monotonic()-started>600:failure='timeout'
   if failure:
    os.killpg(proc.pid,signal.SIGTERM)
    try:proc.wait(timeout=10)
    except subprocess.TimeoutExpired:os.killpg(proc.pid,signal.SIGKILL);proc.wait()
    break
   time.sleep(.5)
  reader.join(timeout=10)
  if reader.is_alive():failure=failure or 'recorder failed to finish'
  if not errors.empty():failure=failure or errors.get_nowait()
 receipt=dict(exit_code=proc.returncode,seconds=round(time.monotonic()-started,2),recorder_failure=failure,valid=False)
 if (job/'final.txt').exists():
  shutil.copy2(job/'final.txt',log/'final.txt')
  try:
   raw=(job/'final.txt').read_text().strip()
   if raw.startswith('```'):raw=raw.split('\n',1)[1].rsplit('```',1)[0]
   answer=json.loads(raw);(log/'answer.json').write_text(json.dumps(answer,indent=2)+'\n');receipt['valid']=proc.returncode==0 and not failure
  except ValueError as exc:receipt['parse_error']=str(exc)
 receipt['inputs_unchanged']=all(hashlib.sha256((job/k).read_bytes()).hexdigest()==v for k,v in hashes.items())
 shutil.copy2(job/'input-hashes.json',log/'input-hashes.json');shutil.copy2(job/'TASK.md',log/'TASK.md')
 (log/'receipt.json').write_text(json.dumps(receipt,indent=2)+'\n');print(json.dumps(receipt),flush=True)
if __name__=='__main__':main()
