from pathlib import Path
import concurrent.futures, hashlib, json, subprocess, time
ROOT=Path(__file__).resolve().parent; BASE=Path('/tmp/d1-flash-narrative-20261018')
MODEL='gemini-3.8-flash-high'
TASK='''Produce a detailed observational breakdown of this short Destiny 1 walkthrough clip. This is video annotation, not coding or a mission guide. Read manifest.json, then inspect BOTH clip.mp4 and clip.wav using your media tools. Do not substitute prior Destiny knowledge for observation. The clip has 1fps video and continuous audio; brief inputs may be missed.

Write observations.json promptly, then finish. No further research is needed. Only read/write this chunk workspace and your own tool outputs. Do not access other workspaces, source code, captures, conversation histories, the internet, or other agents/models. Do not install anything. A couple of focused replays are allowed for unclear audio, but finish within this turn. Use the direct file-writing tool to save the JSON. Do not run shell commands; their nested sandbox is unavailable in this environment. The coordinator validates JSON afterward.

Record the full sequence: menus/cutscenes/loading; movement, turns, climbs, jumps and room/landmark crossings; interaction prompts versus actual visible activation; weapon pickups; enemy first sightings, actual visible spawning versus entering camera view, combat and individual/last-visible kills; objective/UI updates; doors/barriers changing; dialogue onset/continuation/end, music changes and distinctive SFX. Include significant stretches of fighting or waiting as intervals instead of listing every bullet. A room looking empty does not prove all enemies died. No unsupported causal language: distinguish 'dialogue begins after visible kill' from 'kill caused dialogue'. Mark off-camera/ambiguous events as such. Cutscene actors are not player movement. Death/retry/loading breaks continuity.

Paraphrase speech rather than transcribing the whole dialogue. An optional identifying quote may contain at most 4 words; omit it when uncertain. Do not invent inaudible words. Separate what is heard from what subtitles show and from environmental inference. Do not invent game-world coordinates or exact controller/sensor IDs.

All seconds must be ABSOLUTE ORIGINAL VIDEO times = local clip time + manifest clip_start_seconds. Record interval uncertainty. Include events in context overlap but mark in_core based on event start; a cue already underway at clip start must have onset_observed:false. Every event has stable id 'MISSION-CHUNK-eNN'.

JSON schema:
{"mission":"guardian|spire","chunk":0,"coverage":{"video_read":true,"audio_read":true,"limitations":[]},"events":[{"id":"...","start_seconds":0,"end_seconds":1,"time_uncertainty_seconds":1,"in_core":true,"kind":"movement|interaction|combat|enemy_appearance|dialogue|music|sfx|objective|environment|menu|cinematic|loading|death|waiting","description":"concrete observation","evidence":["visual","audio","subtitle","hud"],"onset_observed":true,"speech_paraphrase":null,"short_quote":null,"apparent_immediate_context":"what occurs nearby in time; not a cause assertion","confidence":"high|medium|low","uncertainty":[]}],"movement_summary":{"start_visible_location":"describe visible landmarks, no unsupported proper names","segments":[{"start_seconds":0,"end_seconds":1,"description":"relative motion and landmarks","evidence_event_ids":[]}],"end_visible_location":"...","continuity_breaks":[]},"unresolved":[]}

Use the actual manifest mission/chunk values. Include all observed dialogue turns and material events. Roughly 10–35 events in an active clip is reasonable, but let the evidence determine count. A menu-only clip can be shorter. Do not fill timestamps with guessed events merely to achieve a count. Do not edit this task or manifest. Finish after writing valid JSON.
'''

def profile(work):
 base=str(BASE.resolve()); own=str(work.resolve())
 lines=['(version 1)','(allow default)']
 for p in ['/Users/nickgregory/dev/d1','/Users/nickgregory/.codex','/Users/nickgregory/.ssh','/private/tmp/d1-argon-baseline-20261018']:
  lines.append('(deny file-read* file-write* (subpath '+json.dumps(p)+'))')
 lines.append('(deny file-read* file-write* (require-all (subpath '+json.dumps(base)+') (require-not (subpath '+json.dumps(own)+'))))')
 lines.append('(deny file-write* (literal '+json.dumps(str((work/'manifest.json').resolve()))+'))')
 return '\n'.join(lines)+'\n'

def check(path,manifest):
 d=json.loads(path.read_text());assert d['mission']==manifest['mission'] and d['chunk']==manifest['chunk'];assert isinstance(d['events'],list)
 for e in d['events']:
  assert manifest['clip_start_seconds']-2<=e['start_seconds']<=e['end_seconds']<=manifest['clip_end_seconds']+2,(path,e)
 return d

def run(work):
 m=json.loads((work/'manifest.json').read_text());tag=f"{m['mission']}-{m['chunk']:02d}";out=ROOT/'observations'/tag;out.mkdir(parents=True,exist_ok=True)
 if (out/'receipt.json').exists() and json.loads((out/'receipt.json').read_text()).get('valid'):return
 conversation=None
 oldstream=out/'stream.jsonl'
 if oldstream.exists():
  for line in oldstream.read_text().splitlines():
   try:event=json.loads(line)
   except ValueError:continue
   if event.get('event')=='init':conversation=event.get('conversation_id')
  attempt=1
  while (out/f'attempt-{attempt:02d}-stream.jsonl').exists():attempt+=1
  for filename in ('stream.jsonl','stderr.log','launch.json','receipt.json'):
   old=out/filename
   if old.exists():old.rename(out/f'attempt-{attempt:02d}-{filename}')
 (work/'TASK.md').write_text(TASK);sb=ROOT/(tag+'.sb');sb.write_text(profile(work))
 cmd=['sandbox-exec','-f',str(sb),'/opt/homebrew/bin/agy','--model',MODEL,'--dangerously-skip-permissions','--disable-slash-commands','--output-format','stream-json','--print-timeout','0','-p','Read TASK.md and manifest.json, inspect clip.mp4 AND clip.wav, and write observations.json. Complete this bounded annotation task now; do not investigate implementation.']
 if conversation:
  cmd[cmd.index('--model'):cmd.index('--model')]=['--conversation',conversation]
  cmd[-1]='Resume after local disk exhaustion. Space is recovered. Your previous media observations remain in this same conversation; no expected answers or oracle feedback have been supplied. Read updated TASK.md, use direct write_to_file to save observations.json and finish. Do not run shell commands or investigate disk space; the coordinator handles that. Reopen media only if needed. Finish the bounded annotation now.'
 started=time.time();(out/'launch.json').write_text(json.dumps({'command':cmd,'cwd':str(work),'started':started},indent=2))
 status=None
 with (out/'stream.jsonl').open('w') as stdout,(out/'stderr.log').open('w') as stderr:
  try: status=subprocess.run(cmd,cwd=work,stdout=stdout,stderr=stderr,timeout=600).returncode
  except subprocess.TimeoutExpired: status='timeout'
 receipt={'exit_code':status,'seconds':time.time()-started,'valid':False,'model_requested':MODEL}
 try:
  data=check(work/'observations.json',m);receipt['valid']=True;receipt['event_count']=len(data['events']);receipt['coverage_claim']=data.get('coverage');(out/'observations.json').write_bytes((work/'observations.json').read_bytes());receipt['sha256']=hashlib.sha256((out/'observations.json').read_bytes()).hexdigest()
 except Exception as e: receipt['validation_error']=str(e)
 (out/'receipt.json').write_text(json.dumps(receipt,indent=2)+'\n');print(tag,json.dumps(receipt),flush=True)
if __name__=='__main__':
 jobs=sorted(BASE.glob('*/chunk-*'))
 with concurrent.futures.ThreadPoolExecutor(4) as pool:list(pool.map(run,jobs))
