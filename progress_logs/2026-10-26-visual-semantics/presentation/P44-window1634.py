#!/usr/bin/env python3
"""One prearmed ordinary launch, known boundary, fixed observation and cleanup."""
import argparse
import hashlib
import json
from pathlib import Path
import signal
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


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--pid', required=True, type=int)
    parser.add_argument('--start-ticks', required=True, type=int)
    parser.add_argument('--mode', required=True, choices=('scene', 'activity'))
    parser.add_argument('--output', required=True, type=Path)
    parser.add_argument('--trace', required=True, type=Path)
    parser.add_argument('--launch', required=True, action='store_true')
    args = parser.parse_args()
    args.output.mkdir(exist_ok=False)
    reader = __import__('P44_f5_authority_read1628')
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
    result = dict(id='P44-window1634',mode=args.mode,pid=args.pid,start_ticks=args.start_ticks,
                  started_unix=time.time(),status='prepared',steps=[],native_field_writes=0,
                  setup='One guarded known floor hop; ordinary bounded crossing. No health/enemy/progress/policy/cache writes.')
    guardian, serial, recorder = None, 0, None

    def command(label, words):
        started = time.time()
        completed = subprocess.run([sys.executable, '/run/tools/rpcs3ctl.py', *words],
                                   capture_output=True, text=True, timeout=25)
        save(args.output/(label+'.command.json'),dict(argv=words,start=started,end=time.time(),
             returncode=completed.returncode,stdout=completed.stdout,stderr=completed.stderr))
        if completed.returncode:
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
                                         character=CHARACTER,current=selected)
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
        startup = None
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
                zero, nine = observed['controllers']['0'], observed['controllers']['9']
                if nine['Marker']!=255 or nine['StartTick']!=-1:
                    raise RuntimeError('scope target is not the fresh stopped constructor')
                if zero['Marker']==0 and zero['StartTick']>=0:
                    startup=observed
                    break
            time.sleep(.25)
        if startup is None:
            raise RuntimeError('bounded initial source/startup qualification did not arrive')
        result['guardian']=guardian
        result['startup_native_start']=startup['controllers']['0']['StartTick']
        sensitive_start=time.monotonic()
        sensitive=False
        while time.monotonic()-sensitive_start<10:
            path, before, after=image('startup-sensitive-'+str(serial),56)
            if not before['qualified'] or not after['qualified']:
                raise RuntimeError('startup source/owner changed before the sensitive baseline')
            yellow=yellow_count(path)
            result['steps'].append(dict(kind='startup-caption-readiness',path=str(path),yellow=yellow,minimum=100))
            if yellow>100:
                sensitive=True
                break
            time.sleep(.5)
        result['startup_caption_sensitive']=sensitive
        if not sensitive:
            # Preserve a complete baseline before refusing the later field
            # context. Empty pixels never establish silence or no effect.
            time.sleep(max(0,20-(time.monotonic()-sensitive_start)))
            raise RuntimeError('startup caption sensitivity absent; ownership crossing unexecuted')
        # Reuse the fixed-caption readiness idea from739, with a Steppes ROI
        # independently checked against actual369 frames. This is not silence.
        drain_start=time.monotonic()
        time.sleep(20)
        clear=0
        while time.monotonic()-drain_start<35:
            path, before, after = image('drain-'+str(serial),56)
            if not before['qualified'] or not after['qualified']:
                raise RuntimeError('source/owner changed while qualifying the quiet baseline')
            yellow=yellow_count(path)
            result['steps'].append(dict(kind='caption-readiness',path=str(path),ROI=ROI,yellow=yellow,maximum=20))
            clear=clear+1 if yellow<=20 else 0
            if clear==3:
                break
            time.sleep(.5)
        if clear!=3:
            raise RuntimeError('readable startup dialogue did not drain in the bounded readiness window')
        selector, _ = latest_selection(args.trace)
        if selector!=route['selector_hex']:
            raise RuntimeError('actual selected activity changed before the known floor')
        baseline, _ = sample('before-known-floor',56)
        if not baseline['qualified']:
            raise RuntimeError('exact baseline/source refused before any relocation')
        actor=json.loads(command('known-floor-discovery',['memory','actor','--physics-component','auto']))
        if actor['uuid']!=route['game_uuid'] or actor['physics']['owner']!=guardian or current()!=56:
            raise RuntimeError('known floor source/UUID/owned physics differs')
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
        while time.monotonic()-boundary<20:
            observed, _ = sample('post-crossing')
            if observed['qualified'] and observed['context']['Current']==48:
                target=observed['controllers']['9']
                matches=(target['Marker']==255 and target['StartTick']==-1) if args.mode=='scene' else (target['Marker']==0 and target['StartTick']>=0)
                qualified_target=qualified_target or matches
            elapsed=time.monotonic()-boundary
            if elapsed>=next_image:
                try:
                    image('post-'+str(serial),48)
                except Exception as error:
                    result['steps'].append(dict(kind='original-refused',time=time.time(),error=str(error)))
                next_image=elapsed+1
            time.sleep(.1)
        result.update(status='refused' if setup_error else 'captured',setup_error=setup_error,error=setup_error,
                      expected_native_target_observed=qualified_target,
                      visible_result='Unreviewed originals; no visible/audio grade from this caller.')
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
