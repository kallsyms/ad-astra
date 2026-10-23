"""Run isolated CLI comparisons with explicit input and execution receipts."""
from concurrent.futures import ThreadPoolExecutor, as_completed
from pathlib import Path
import base64
import gzip
import hashlib
import json
import os
import shutil
import subprocess
import time
import threading

ROOT=Path(__file__).resolve().parent
WORK=Path('/private/tmp/d1-model-video-20261021')
MODELS={'sol':'gpt-6.1-sol','astra':'gpt-6-astra','opus':'claude-opus-5-5'}

CONTRACT='''You are reconstructing retail Destiny 1 mission behavior from a recorded playthrough and static package evidence. This is a blinded research trial, not server implementation. Work only with provided inputs. Do not use the web, other agents, prior answers, repository code, captures, memories, or paths outside this trial. Do not modify inputs. No gameplay testing.

Produce TWO complementary outputs: a chronological narrative of visible events and their plausible causal relationships, and a movement/location narrative correlated with authored features/controllers where justified. Be specific enough to guide trigger reconstruction, not a generic video summary.

Images are sampled at 1 fps, timestamped in original-video seconds. NO audio is provided. Readable subtitles can establish displayed dialogue, but do not invent audible words, music or SFX. A subtitle catalog is not proof a line played. Paraphrase speech, do not transcribe long dialogue. A timestamp label is external to the game HUD. Inspect the complete assigned interval, preserve meaningful transitions and report unseen/uncertain intervals.

Distinguish observation from inference: enemy first entering view is not necessarily a spawn; a prompt is not an interaction; a visible final kill is not proof every member died; temporal adjacency is not causation. A prior unseen prerequisite may explain a later event. Native execution may be armed before visible playback, and sensor report timing need not equal visible entry. Consider competing explanations and specify what further evidence discriminates them. A global notice does not classify all actors in view. Do not substitute lore for evidence.

Geometry is partial: authored volume vertices, object origins, activity points and package controller definitions, NOT full environment triangles, walkable floor, active collision or a registered camera pose. Native names are hints, not proof. Same XYZ may occur in multiple phases. Preserve map, scope, controller family/key/index and source IDs; map -1 is unresolved. Never assume a guessed point is measured player XYZ. Region aliases are provided context, not discoveries. Exact player XYZ should stay null unless independently registered with evidence.

Use tools economically: inspect supplied imagery first, read geometry/index.json, query relevant map records and controller definitions rather than dumping whole files. All attached images are already in the initial message. Additional individual frames are available under frames/ for close inspection. Shell commands may only read local inputs or make temporary helpers under scratch/. Do not read authentication/configuration or other session data.

Return one JSON object, no markdown fences, with:
{
 "events":[{"id":"e01","start_seconds":0,"end_seconds":1,"kind":"movement|interaction|combat|enemy_appearance|dialogue_subtitle|objective|environment|cinematic|menu|loading|death|waiting","description":"observed narrative","evidence_frames":[0],"observed_vs_inferred":"observed|mixed|inferred","uncertainty":[]}],
 "movement":[{"start_seconds":0,"end_seconds":1,"description":"path relative to visible landmarks","region":null,"map_bubble":null,"feature_ids":[],"controller_ids":[],"player_xyz":null,"confidence":"low|medium|high","evidence_frames":[0],"uncertainty":[]}],
 "causal_hypotheses":[{"effect_event_ids":["e01"],"candidate_cause":"specific proposed trigger","cause_event_ids":[],"evidence_frames":[0],"feature_ids":[],"controller_ids":[],"support":"observation_only|static_supported|unresolved","confidence":"low|medium|high","alternatives":[],"needed_to_discriminate":"specific missing evidence"}],
 "coverage":{"frames_inspected":[],"unseen_intervals":[],"audio_available":false,"limitations":[]},
 "last_location":{"time_seconds":0,"region":null,"map_bubble":null,"visible_landmarks":[],"player_xyz":null,"uncertainty":[]},
 "unresolved":[]
}
Use integer source-video timestamps, generally 15–40 meaningful events for a two-minute clip. Record geometry associations only when you can cite an actual supplied identifier. Null is preferable to fabricated precision. Report uncertainty honestly without omitting clearly visible behavior.
'''


def link_tree(source,target,allow_images=True):
    target.mkdir(parents=True,exist_ok=True)
    for p in source.rglob('*'):
        if not p.is_file() or (not allow_images and p.suffix in ('.png','.jpg')):
            continue
        q=target/p.relative_to(source)
        q.parent.mkdir(parents=True,exist_ok=True)
        if not q.exists():os.link(p,q)


def extract_answer(text):
    original = text
    text = text.strip()
    try:
        return json.loads(text), None
    except json.JSONDecodeError:
        pass
    decoder = json.JSONDecoder()
    candidates = []
    position = 0
    required = {'events', 'movement', 'causal_hypotheses', 'coverage', 'last_location', 'unresolved'}
    while position < len(text):
        start = text.find('{', position)
        if start < 0:
            break
        try:
            value, end = decoder.raw_decode(text, start)
        except json.JSONDecodeError:
            position = start + 1
            continue
        if isinstance(value, dict) and required <= value.keys():
            candidates.append((value, start, end))
        position = end
    if not candidates:
        raise ValueError('No complete answer JSON object in final result')
    answer, start, end = candidates[-1]
    # Keep the final complete answer verbatim; never merge or repair its fields.
    return answer, {
        'method': 'last complete top-level answer object; no field edits',
        'complete_answer_objects': len(candidates),
        'prefix_characters': start,
        'suffix_characters': len(text) - end,
        'original_result_sha256': hashlib.sha256(original.encode()).hexdigest(),
    }


def parse_answer(text):
    return extract_answer(text)[0]


def make_workspace(model,mission,chunk,condition,stage):
    tag=f'{model}-{mission}-{chunk:02d}-{condition}-{stage}'
    path=WORK/'jobs'/tag
    path.mkdir(parents=True,exist_ok=True)
    (path/'scratch').mkdir(exist_ok=True)
    source=WORK/'assets'/mission/f'chunk-{chunk:02d}'
    link_tree(source,path)
    if stage!='observe':
        link_tree(WORK/'assets'/mission/'geometry',path/'geometry',condition!='numeric')
    if condition=='surfaces':
        link_tree(WORK/'surface-assets',path/'surfaces')
    manifest=json.loads((path/'manifest.json').read_text())
    images=manifest['frames'] if condition in ('dense','full','cross_review') else manifest['sheets']
    image_paths=[path/i['path'] for i in images]
    prompt=CONTRACT+f"\nMission: {mission}. Interval: {manifest['clip_start_seconds']}–{manifest['clip_end_seconds']} seconds; core {manifest['core_start_seconds']}–{manifest['core_end_seconds']}. Images are in chronological order.\n"
    if condition in ('dense','full','cross_review'):
        prompt+='Every one-second frame is attached individually.\n'
    else:
        prompt+='Every one-second frame appears on an attached 3-column by 2-row contact sheet, read left-to-right then top-to-bottom. Open individual frames to resolve small HUD/subtitle details.\n'
    if stage=='observe':
        prompt+='This is the observation-first stage. Geometry is intentionally withheld. Fill observations, relative movement and tentative causal hypotheses from imagery alone. Leave authored IDs and native map identities unresolved. Your output will be frozen before a separate spatial pass.\n'
    elif stage=='locate':
        previous=WORK/'jobs'/f'{model}-{mission}-{chunk:02d}-{condition}-observe'/'answer.json'
        if condition=='cross_review':
            previous=ROOT/'runs'/f'opus-{mission}-{chunk:02d}-full-combined'/'answer.json'
        shutil.copy2(previous,path/'frozen-observations.json')
        prompt+='Read frozen-observations.json: preserve its events exactly, including uncertainties. Now add/refine movement and causal hypotheses using geometry. Do not rewrite the observation ledger; report suspected observation errors in unresolved.\n'
    elif condition=='numeric':
        prompt+='Geometry is provided numerically only for this condition; do not generate your own rendered geometry during this controlled comparison.\n'
    else:
        prompt+='Geometry includes top-down map-N.png and oblique map-N-iso.png / side views, alongside exact JSON and package controller definitions. Inspect relevant rendered views as well as source records.\n'
    if condition=='cross_review':
        prompt+='\nThis is a separately registered cross-model review. The frozen file contains the prior video ledger and its candidate causal/spatial explanations. Preserve the event ledger exactly, but independently audit its explanations against the supplied imagery and static package records. Identify unsupported claims, missing prerequisites and alternative producers. Correct causal and movement hypotheses where the sources justify it; name remaining uncertainty. Do not assume the prior candidate is correct or that its confidence label establishes a native edge. No external oracle, current server implementation or capture is supplied.\n'
    if condition=='surfaces':
        prompt+='\nSupplemental condition: surfaces/index.json and surfaces/*.png supply partial decoded STATIC PHYSICAL SURFACES of map 14, including a source-centered tower crop. This is additional evidence, not complete rendered scenery or camera registration. Inspect index.json, at least two detail views, and a top view. The compressed JSON contains original decoded coordinates and source instances but is ~218 MB expanded: do not dump it. It may help identify broad shapes; do not infer missing surfaces or actual player coordinates from a matching name. No player path or expected trigger answer is drawn.\n'
    if condition == 'full':
        prompt += "\nComplete-video continuation: use all frames, including cinematics, menus, loading and post-mission sections. The atlas describes this mission only; do not force Tower or unrelated scenery into mission map IDs. No extra partial physical surface supplement is supplied in this common baseline. All images are already attached. Bound static exploration to roughly 12 focused tool calls and at most 6 supplemental image reads; if the sources cannot discriminate, report the ambiguity rather than exhaustively dumping resources. Do not omit observations just because localization is unresolved.\n"
        if chunk:
            previous = ROOT/'runs'/f'{model}-{mission}-{chunk-1:02d}-full-combined'/'answer.json'
            prior = json.loads(previous.read_text())
            continuation = {
                'evidence_status': 'Previous chunk model output, not independently verified ground truth. Re-evaluate inferred map IDs and causal explanations against current imagery.',
                'last_location': prior['last_location'],
                'recent_events': prior['events'][-8:],
                'recent_movement': prior['movement'][-3:],
                'unresolved': prior['unresolved'],
            }
            (path/'previous-context.json').write_text(json.dumps(continuation, indent=2)+'\n')
            prompt += 'Read previous-context.json for continuity. Its event IDs belong to the previous chunk, so do not cite them as current cause/effect event IDs. Carry uncertainty forward, not presumed certainty.\n'
        else:
            prompt += 'This is the beginning of the complete source video; there is no prior observed player position.\n'
    (path/'TASK.md').write_text(prompt)
    profile=ROOT/f'{tag}.sb'
    deny=[Path('/Users/nickgregory/dev/d1'),Path('/Users/nickgregory/.ssh'),
          Path('/private/tmp/d1-argon-baseline-20261018'),
          Path('/private/tmp/d1-flash-narrative-20261018')]
    rules=['(version 1)','(allow default)']
    rules += [f'(deny file-read* file-write* (subpath "{p}"))' for p in deny]
    rules += ['(deny file-read-data (subpath "/Users/nickgregory/.codex/sessions"))',
              '(allow file-read-metadata (literal "/private/tmp/d1-model-video-20261021") (literal "/private/tmp/d1-model-video-20261021/jobs"))']
    rules += [f'(deny file-read* file-write* (require-all (subpath "{WORK}") (require-not (subpath "{path}"))))']
    for name in ('frames','sheets','geometry','surfaces'):
        rules.append(f'(deny file-write* (subpath "{path/name}"))')
    for name in ('manifest.json','input-hashes.json','TASK.md','frozen-observations.json','previous-context.json'):
        rules.append(f'(deny file-write* (literal "{path/name}"))')
    profile.write_text('\n'.join(rules)+'\n')
    return tag,path,prompt,image_paths,profile


def run_one(model,mission,chunk,condition,stage='combined'):
    tag,path,prompt,images,profile=make_workspace(model,mission,chunk,condition,stage)
    logs=ROOT/'runs'/tag
    logs.mkdir(parents=True,exist_ok=True)
    receipt_path=logs/'receipt.json'
    if receipt_path.exists() and json.loads(receipt_path.read_text()).get('valid'):
        return tag,'already complete'
    if (logs/'events.jsonl.gz').exists():
        raise RuntimeError(f'Preserve and explicitly resume/retry the existing attempt: {tag}')
    if model=='opus':
        command=['/Users/nickgregory/.local/bin/claude','--safe-mode','--setting-sources','',
                 '--strict-mcp-config','--model',MODELS[model],'--effort','high',
                 '--no-session-persistence','--tools','Read,Bash','--allowedTools','Read,Bash',
                 '--permission-mode','dontAsk','--output-format','stream-json','--verbose',
                 '--input-format','stream-json','-p']
        content=[{'type':'text','text':prompt}]
        for image in images:
            content.extend([{'type':'text','text':image.name},
                {'type':'image','source':{'type':'base64','media_type':'image/jpeg',
                    'data':base64.b64encode(image.read_bytes()).decode()}}])
        stdin=json.dumps({'type':'user','message':{'role':'user','content':content}})+'\n'
    else:
        command=['/opt/homebrew/lib/node_modules/@openai/codex/node_modules/@openai/codex-darwin-arm64/vendor/aarch64-apple-darwin/bin/codex','exec','--ignore-user-config','--ignore-rules',
                 '--ephemeral','--skip-git-repo-check','--dangerously-bypass-approvals-and-sandbox',
                 '-C',str(path),'-m',MODELS[model],'-c','model_reasoning_effort="high"',
                 '-c','project_doc_max_bytes=0','--json','-o',str(path/'final.txt'),
                 '-i',','.join(str(p) for p in images),'-']
        stdin=prompt
    command=['sandbox-exec','-f',str(profile)]+command
    launch={'model_requested':MODELS[model],'effort':'high','condition':condition,'stage':stage,
            'mission':mission,'chunk':chunk,'image_attachments':len(images),
            'image_hashes':{str(p.relative_to(path)):hashlib.sha256(p.read_bytes()).hexdigest() for p in images},
            'command':command,'prompt_sha256':hashlib.sha256(prompt.encode()).hexdigest(),
            'started_unix':time.time()}
    (logs/'launch.json').write_text(json.dumps(launch,indent=2)+'\n')
    started=time.monotonic()
    with (logs/'stderr.log').open('w') as stderr, gzip.open(logs/'events.jsonl.gz','wt') as stream:
        environment=os.environ.copy()
        for key in ('CODEX_SESSION_ID','CODEX_THREAD_ID','CODEX_TOOL_CALL_ID'):
            environment.pop(key,None)
        proc=subprocess.Popen(command,cwd=path,env=environment,stdin=subprocess.PIPE,stdout=subprocess.PIPE,
                              stderr=stderr,text=True,start_new_session=True)
        (logs/'pid').write_text(str(proc.pid))
        def send_input():
            try:
                proc.stdin.write(stdin)
                proc.stdin.close()
            except BrokenPipeError:
                pass

        def drain_output():
            with (logs/'activity.jsonl').open('w') as activity:
                for line in proc.stdout:
                    stream.write(line)
                    stream.flush()
                    try:
                        message = json.loads(line)
                        item = message.get('item', {})
                        summary = {'unix': time.time(), 'type': message.get('type'),
                                   'item_type': item.get('type')}
                        if message.get('type') == 'error':
                            summary['error'] = message.get('message')
                        activity.write(json.dumps(summary)+'\n')
                        activity.flush()
                    except json.JSONDecodeError:
                        pass

        writer = threading.Thread(target=send_input, daemon=True)
        reader = threading.Thread(target=drain_output, daemon=True)
        writer.start()
        reader.start()
        try:
            code = proc.wait(timeout=1200)
        except subprocess.TimeoutExpired:
            import signal
            os.killpg(proc.pid, signal.SIGTERM)
            try:
                proc.wait(timeout=15)
            except subprocess.TimeoutExpired:
                os.killpg(proc.pid, signal.SIGKILL)
                proc.wait()
            code = 'timeout'
        writer.join(timeout=5)
        reader.join(timeout=15)
    stdout = gzip.open(logs/'events.jsonl.gz','rt').read()
    receipt={'exit_code':code,'seconds':round(time.monotonic()-started,2),'valid':False}
    try:
        messages=[json.loads(l) for l in stdout.splitlines() if l.startswith('{')]
        if model=='opus':
            init=next(m for m in messages if m.get('type')=='system' and m.get('subtype')=='init')
            receipt['model_reported']=init.get('model')
            result=next(m for m in reversed(messages) if m.get('type')=='result')
            receipt['result_subtype']=result.get('subtype')
            receipt['usage']=result.get('modelUsage')
            receipt['is_error']=result.get('is_error')
            answer,recovery=extract_answer(result.get('result',''))
        else:
            answer,recovery=extract_answer((path/'final.txt').read_text())
            receipt['usage']=[m.get('usage') for m in messages if m.get('type')=='turn.completed']
            receipt['model_reported']=None
        if recovery:
            receipt['format_recovery'] = recovery
        for key in ('events','movement','causal_hypotheses','coverage','last_location','unresolved'):
            assert key in answer,key
        if stage=='locate':
            prior=json.loads((path/'frozen-observations.json').read_text())
            receipt['observations_preserved']=answer['events']==prior['events']
        (path/'answer.json').write_text(json.dumps(answer,indent=2)+'\n')
        shutil.copy2(path/'answer.json',logs/'answer.json')
        receipt.update(valid=code==0,events=len(answer['events']),movements=len(answer['movement']),
                       hypotheses=len(answer['causal_hypotheses']))
    except Exception as error:
        receipt['error']=str(error)
    receipt_path.write_text(json.dumps(receipt,indent=2)+'\n')
    print(tag,json.dumps(receipt),flush=True)
    return tag,receipt


def run_condition(model,mission,chunk,condition):
    if condition=='cross_review':
        return run_one(model,mission,chunk,condition,'locate')
    if condition=='staged':
        _,receipt=run_one(model,mission,chunk,condition,'observe')
        if isinstance(receipt,dict) and not receipt.get('valid'):
            return
        return run_one(model,mission,chunk,condition,'locate')
    return run_one(model,mission,chunk,condition)


if __name__=='__main__':
    import argparse
    parser=argparse.ArgumentParser()
    parser.add_argument('--conditions',nargs='+',default=['numeric','rendered','dense','staged'])
    parser.add_argument('--models',nargs='+',default=list(MODELS))
    parser.add_argument('--clips',nargs='+',default=['guardian:4','spire:4'])
    parser.add_argument('--workers',type=int,default=3)
    args=parser.parse_args()
    jobs=[(model,*clip.split(':'),condition) for condition in args.conditions
          for clip in args.clips for model in args.models]
    with ThreadPoolExecutor(max_workers=args.workers) as pool:
        futures=[pool.submit(run_condition,m,n,int(c),condition) for m,n,c,condition in jobs]
        for future in as_completed(futures):
            future.result()
