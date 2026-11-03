#!/usr/bin/env python3
"""One prearmed pending-startup/source transition and fixed observation window."""
import argparse
import hashlib
import json
from pathlib import Path
import signal
import sqlite3
import subprocess
import sys
import time

from PIL import Image
import rpcs3ctl as ctl
from rpcs3_assist_probe import player_snapshot

PRIVATE = Path('/run/private')
CHARACTER = 0x2000000021f35ec8
UTILITY_SHA = '9738f28e3623623b832ba355fcb380e04298aa989cf2ebc9a9869ecb2121e8dc'
ROI = (340, 590, 970, 650)


def save(path, value):
    with path.open('x') as output:
        json.dump(value, output, indent=2)
        output.write('\n')


def yellow_count(path):
    # Readiness classification only. Originals are retained without cropping.
    with Image.open(path) as source:
        pixels = source.convert('RGB').crop(ROI).getdata()
        return sum(red >= 200 and green >= 200 and blue <= 80 and abs(red-green) <= 25
                   for red, green, blue in pixels)


class StartupNotReady(ValueError):
    pass


def startup_state(database, instance=None):
    # SQLite reads its own WAL consistently; no raw file copy or cached state.
    with sqlite3.connect('file:'+str(database)+'?mode=ro', uri=True, timeout=1) as source:
        rows = [(key, json.loads(raw)) for key, raw in source.execute(
            'select id,state_json from game_instances where id like ?', ('dark-within-%',))]
    candidates = []
    for key, value in rows:
        state = value.get('state', {})
        pending = state.get('startupPresentation')
        if isinstance(pending, dict) and (key == instance if instance else pending.get('status') == 'pending'):
            candidates.append(dict(instance=key, scene=state.get('scene'),
                                   sceneEpoch=state.get('sceneEpoch'), startup=pending))
    if not candidates and instance is None:
        raise StartupNotReady('new startup has not armed yet')
    row, = candidates
    return row


def pending_source(database, expected=None, minimum_ms=8000):
    row = startup_state(database, expected['instance'] if expected else None)
    pending = row['startup']
    if expected is None and row['scene'] is None and row['sceneEpoch'] in (None,0):
        raise StartupNotReady('initial script source has not settled yet')
    if row['scene'] != 'route-7-0' or row['sceneEpoch'] != 1 or pending.get('status') != 'pending':
        raise ValueError('original startup is not pending in its admitted route7 source')
    for key, maximum in [('deadline', 9007199254740991), ('targetTick', 0x7fffffff),
                         ('sceneIndex', 0x7fffffff), ('nativeEpoch', 255), ('occurrence', 9007199254740991)]:
        value = pending.get(key)
        if type(value) is not int or not 0 <= value <= maximum:
            raise ValueError('startup integer domain differs: '+key)
    if pending['sceneIndex'] != 56 or pending['nativeEpoch'] != 0 or pending['occurrence'] != 1:
        raise ValueError('cold original startup source differs')
    seed = pending.get('seed')
    if not isinstance(seed, str) or len(seed) != 16 or int(seed, 16) < 0:
        raise ValueError('startup seed is not the exact bounded source token')
    if expected is not None and row != expected:
        raise ValueError('original startup/source changed before the single relocation')
    margin = pending['deadline'] - time.time()*1000
    if margin < minimum_ms:
        raise ValueError('startup deadline has insufficient measured crossing margin')
    return row, margin


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--pid', required=True, type=int)
    parser.add_argument('--start-ticks', required=True, type=int)
    parser.add_argument('--mode', required=True, choices=('scene', 'activity'))
    parser.add_argument('--output', required=True, type=Path)
    parser.add_argument('--trace', required=True, type=Path)
    parser.add_argument('--db', required=True, type=Path)
    parser.add_argument('--launch', required=True, action='store_true')
    args = parser.parse_args()
    args.output.mkdir(exist_ok=False)
    reader = __import__('P44_child_phase_read1732')
    base = reader.load(PRIVATE/'P12-direct-wrapper-read192.py', reader.BASE_SHA, 'scope_base192')
    binding = reader.load(PRIVATE/'read_binding001.py', reader.BINDING_SHA, 'scope_binding060')
    utility = reader.load(PRIVATE/'P36-f5-readiness399.py', UTILITY_SHA, 'scope_utility399')
    from rpcs3_mission_route import latest_selection
    route = json.loads((PRIVATE/'boundary1634.json').read_text())
    hop, = route['hops']
    assert hop['from_bubble'] == 56 and hop['to_bubble'] == 48
    client = ctl.PineClient(28012, timeout=3)
    base.process_guard(args.pid, args.start_ticks)
    if client.query_string('uuid') != base.UUID or client.status()['status'] != 'running':
        raise ValueError('owned game must already be running before prearming launch')
    result = dict(id='P44-window1745',mode=args.mode,pid=args.pid,start_ticks=args.start_ticks,
                  started_unix=time.time(),status='prepared',steps=[],native_field_writes=0,
                  setup='One guarded known floor hop; ordinary bounded crossing. No health/enemy/progress/policy/cache writes.')
    guardian, serial, recorder = None, 0, None

    def command(label, words, allow_empty_physics=False):
        started = time.time()
        completed = subprocess.run([sys.executable, '/run/tools/rpcs3ctl.py', *words],
                                   capture_output=True, text=True, timeout=25)
        save(args.output/(label+'.command.json'),dict(argv=words,start=started,end=time.time(),
             returncode=completed.returncode,stdout=completed.stdout,stderr=completed.stderr))
        if completed.returncode:
            if (allow_empty_physics and completed.returncode == 1 and completed.stderr.strip() ==
                    'error: expected one live player physics body, found component targets: {}'):
                return None
            raise RuntimeError(label+' refused; no dependent controller action follows')
        return completed.stdout

    def current():
        pointer = client.read('read32',0x01abc8ac)
        return client.read('read32',base.pointer(pointer,0x94)+0x90)

    def sample(label, expected=None):
        nonlocal guardian, serial
        serial += 1
        observed = dict(pid=args.pid,start_ticks=args.start_ticks,qualified=False,read_only=True,
                        guest_calls=0,data_writes=0,observed_unix=time.time())
        try:
            actual = current()
            selected = actual if expected is None else expected
            if selected not in (56,48):
                raise ValueError('expected Steppes/Mothyards source has not arrived')
            if actual != selected:
                raise ValueError('native source does not match the requested observation')
            candidate = guardian
            if guardian is None:
                _, candidate = player_snapshot(client)
                binding.snapshot(client,CHARACTER,candidate)
            options = argparse.Namespace(pid=args.pid,start_ticks=args.start_ticks,guardian=candidate,
                                         character=CHARACTER,current=selected,
                                         source_proof=PRIVATE/'P44-native-gap-source1730.json',
                                         phase_source=PRIVATE/'P39-one-shot-phase-source922.json')
            reader.observe(client,options,base,binding,utility,observed)
            guardian = candidate
        except Exception as error:
            observed.update(error_type=type(error).__name__,error=str(error),finished_unix=time.time())
        path = args.output/(f'{serial:04d}-{label}.json')
        save(path,observed)
        result['steps'].append(dict(kind='native',path=str(path),qualified=observed['qualified'],
                                    start=observed['observed_unix'],end=time.time()))
        return observed, path

    def image(label, expected):
        before, before_path = sample(label+'-before',expected)
        path = args.output/(label+'.png')
        start = time.time()
        ctl.screenshot(path,full_screen=True,pid=args.pid,require_window=False)
        end = time.time()
        after, after_path = sample(label+'-after',expected)
        result['steps'].append(dict(kind='original',path=str(path),start=start,end=end,
                                    sha256=hashlib.sha256(path.read_bytes()).hexdigest(),
                                    before=str(before_path),after=str(after_path),
                                    both_qualified=before['qualified'] and after['qualified']))
        return path, before, after

    try:
        movie = args.output/'original.mkv'
        log = (args.output/'recorder.log').open('wb')
        argv = ['ffmpeg','-nostdin','-y','-loglevel','warning','-f','x11grab','-framerate','10',
                '-video_size','1280x720','-i',':99','-t','240','-an','-c:v','libx264',
                '-preset','ultrafast','-crf','24','-threads','1',str(movie)]
        recorder = subprocess.Popen(argv,stdout=log,stderr=log)
        result['recorder'] = dict(pid=recorder.pid,argv=argv,started_unix=time.time(),cap_seconds=240)
        time.sleep(.15)
        if recorder.poll() is not None:
            raise RuntimeError('recorder refused before the ordinary launch input')
        command('one-ordinary-launch',['pad','press','cross','--duration','0.15'])
        deadline = time.monotonic()+90
        original = None
        while time.monotonic()<deadline:
            if args.trace.exists():
                try:
                    selector, selected_at = latest_selection(args.trace)
                    if selected_at>=result['started_unix'] and selector!=route['selector_hex']:
                        raise RuntimeError('actual new activity selector differs; no route action')
                except RuntimeError as error:
                    if 'no activity selection' not in str(error):
                        raise
            observed, _ = sample('arrival',56)
            if observed['qualified']:
                zero = observed['controllers']['0']
                if zero['Marker'] != 255 or zero['StartTick'] != -1:
                    raise RuntimeError('startup0 already left its constructor; no crossing')
                try:
                    original, margin = pending_source(args.db, minimum_ms=14000)
                except StartupNotReady as readiness:
                    result['steps'].append(dict(kind='startup-not-ready',time=time.time(),error=str(readiness)))
                    time.sleep(.25)
                    continue
                result.update(original_pending=original, initial_deadline_margin_ms=margin,
                              guardian=guardian)
                break
            time.sleep(.25)
        if original is None:
            raise RuntimeError('bounded pending startup source did not arrive')
        path, before, after = image('pending-source',56)
        for row in (before, after):
            if not row['qualified'] or (row['controllers']['0']['StartTick'], row['controllers']['0']['Marker']) != (-1,255):
                raise RuntimeError('original0/source changed in the pre-crossing original brackets')
        yellow = yellow_count(path)
        result['pre_crossing_caption_readiness'] = dict(path=str(path), yellow=yellow, maximum=20)
        if yellow > 20:
            raise RuntimeError('pending baseline already has dialogue; no crossing')
        selector, _ = latest_selection(args.trace)
        if selector!=route['selector_hex']:
            raise RuntimeError('actual selected activity changed before the known floor')
        baseline, _ = sample('before-known-floor',56)
        if not baseline['qualified']:
            raise RuntimeError('exact baseline/source refused before any relocation')
        settle_deadline = time.monotonic()+3
        attempt = 0
        while True:
            attempt += 1
            fresh, _ = sample('physics-settle-'+str(attempt),56)
            if not fresh['qualified'] or (fresh['controllers']['0']['StartTick'], fresh['controllers']['0']['Marker']) != (-1,255):
                raise RuntimeError('constructor/source changed during read-only physics settling')
            pending_source(args.db, original, minimum_ms=8000)
            body = command('known-floor-discovery-'+str(attempt),
                           ['memory','actor','--physics-component','auto'], allow_empty_physics=True)
            if body is not None:
                actor = json.loads(body)
                break
            if time.monotonic() >= settle_deadline:
                raise RuntimeError('bounded read-only physics settling expired; no relocation')
            time.sleep(.2)
        if actor['uuid']!=route['game_uuid'] or actor['physics']['owner']!=guardian or current()!=56:
            raise RuntimeError('known floor source/UUID/owned physics differs')
        fresh, _ = sample('final-before-known-floor',56)
        if not fresh['qualified'] or (fresh['controllers']['0']['StartTick'], fresh['controllers']['0']['Marker']) != (-1,255):
            raise RuntimeError('fresh constructor/source differs before relocation')
        final_pending, margin = pending_source(args.db, original, minimum_ms=8000)
        result.update(final_pending=final_pending, final_deadline_margin_ms=margin,
                      final_before_hop_unix=time.time())
        # Standard writer retains its own process/full-owner/physics guards.
        # Any uncertain result aborts; this caller never repeats relocation.
        setup_error = None
        try:
            command('one-known-floor-hop',['memory','actor','--physics-component','auto',
                    '--expect',*[str(v) for v in actor['position']],
                    '--expect-angles',*[str(v) for v in actor['angles']],
                    '--position',*[str(v) for v in hop['position']],
                    '--angles',*[str(v) for v in hop['angles']],
                    '--output',str(args.output/'known-floor-write.json')])
            for action in hop['actions']:
                assert action['kind']=='stick' and action['control']=='left' and action['seconds']<=.2
                command('ordinary-boundary-crossing',['pad','stick','left','--x',str(action['x']),
                        '--y',str(action['y']),'--duration',str(action['seconds'])])
        except Exception as error:
            # A refused readback may follow a real relocation/source change.
            # Do not repeat the write or its dependent movement; retain the
            # complete read-only post-window before closing the owned run.
            setup_error = str(error)
            try:
                command('uncertain-setup-pad-clear',['pad','clear','--all'])
            except Exception as cleanup_error:
                result['setup_pad_cleanup_error'] = str(cleanup_error)
        boundary=time.monotonic()
        result['boundary_input_finished_unix']=time.time()
        qualified_target=False
        next_image=0
        # A fixed full window continues even after a read-only observer refusal.
        # No controller or field write retries happen in this window.
        while time.monotonic()-boundary<45:
            observed, _ = sample('post-crossing')
            if observed['qualified'] and observed['context']['Current']==48:
                target=observed['controllers']['0']
                child=target['child_observation']
                matches=(target['Marker']==255 and target['StartTick']==-1 and child['state']==0) if args.mode=='scene' else (target['Marker']==0 and target['StartTick']>=0 and child.get('substage')=='retained_kind5_child' and child.get('phase1_callback_eligible') is True)
                qualified_target=qualified_target or matches
            elapsed=time.monotonic()-boundary
            if elapsed>=next_image:
                try:
                    image('post-'+str(serial),48)
                except Exception as error:
                    result['steps'].append(dict(kind='original-refused',time=time.time(),error=str(error)))
                next_image=elapsed+1
            time.sleep(.1)
        result['original_after_window'] = startup_state(args.db, original['instance'])
        result['original_startup_retired'] = result['original_after_window']['startup'].get('status') == 'retired'
        result.update(status='refused' if setup_error else 'captured',setup_error=setup_error,error=setup_error,
                      expected_native_target_observed=qualified_target,
                      visible_result='Unreviewed originals; no visible/audio grade from this caller.',
                      native_scope='Activity match requires full-generation exact0 child/kind5 phase1 eligibility; raw returned pair is retained, not an active dialogue-entry proof. SelectedDuration is not elapsed age.')
    except Exception as error:
        result.update(status='refused',error_type=type(error).__name__,error=str(error))
    finally:
        try:
            command('final-pad-clear',['pad','clear','--all'])
        except Exception as error:
            result['pad_cleanup_error']=str(error)
        if recorder is not None and recorder.poll() is None:
            recorder.send_signal(signal.SIGINT)
            try:
                recorder.wait(timeout=10)
            except subprocess.TimeoutExpired:
                recorder.terminate()
                recorder.wait(timeout=5)
        result['finished_unix']=time.time()
        result['recorder_returncode']=recorder.poll() if recorder else None
        save(args.output/'window-result.json',result)
    print(json.dumps({key:result.get(key) for key in ['status','error','expected_native_target_observed']}))
    return 0 if result['status']=='captured' else 2


if __name__=='__main__':
    raise SystemExit(main())
