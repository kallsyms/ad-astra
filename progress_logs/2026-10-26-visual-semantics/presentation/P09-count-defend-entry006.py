#!/usr/bin/env python3
"""One disposable, owned Moon window using the already reviewed helpers."""
import argparse
from datetime import datetime
import json
import math
from pathlib import Path
import re
import subprocess
import shutil
import time
from PIL import Image

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/nvidia-objective-count001/evidence')
CLIENT = 'd1-visual-semantics-objective-count001-client'
SERVER = 'd1-visual-semantics-objective-count001-server'
GUEST = '/run/evidence/count-run006'
CONTROL = '/run/tools/rpcs3ctl.py'
CLIENT_ENV = json.loads((ROOT.parent / 'tools/P09-count-client-env006.json').read_text())
DOCKER = ['docker', 'exec']
for key, value in CLIENT_ENV.items():
    DOCKER += ['-e', key + '=' + value]
DOCKER += [CLIENT]





def execute(args, invoke=subprocess.run, now=time.time, sleep=time.sleep):
    args.output.mkdir(exist_ok=False)
    journal = []
    phase = 'preflight'

    def call(label, command, tolerate_absent=False, timeout=45, tolerate_contact=False, tolerate_outside=False):
        nonlocal phase
        phase = label
        start = now()
        result = invoke(command, capture_output=True, text=True, timeout=timeout)
        (args.output / (label + '.stdout')).write_text(result.stdout)
        (args.output / (label + '.stderr')).write_text(result.stderr)
        journal.append(dict(phase=label, command=command, start=start, end=now(),
                            returncode=result.returncode))
        (args.output / 'commands.json').write_text(json.dumps(journal, indent=2) + '\n')
        if result.returncode and not (tolerate_absent and 'interaction has no entity' in result.stderr) and not (tolerate_contact and 'CaptureObservationRejected: capture no longer has the same one eligible contact' in result.stderr) and not (tolerate_outside and 'RuntimeError: actual capture is not outside at empty rate0' in result.stderr):
            raise RuntimeError(label + ' refused; no dependent input follows')
        return result

    guard = DOCKER + ['python3', '-c',
        'import json,time,struct,math,sys; import read_moon_capture as r; c=r.PineClient(28012); '
        f'assert r.process_identity()==({args.pid},{args.start_ticks}); r.verify_peer(28012,{args.pid}); '
        'assert c.query_string("uuid")==r.UUID; '
        'assert c.read("read32",c.read("read32",0x01abc8ac)+0x90)==8; '
        'p,g=r.player_snapshot(c); clock=c.read("read32",0x01ab6710); '
        'assert clock%4==0 and 0x10000<=clock<0x70000000-16; '
        'began=time.monotonic(); unix=time.time(); '
        'hz,scale,tick=c.read_many([("read32",clock+x) for x in (4,8,12)]); '
        'ended=time.monotonic(); clock_after=c.read("read32",0x01ab6710); '
        'observed=dict(pointer=clock,pointer_after=clock_after,hz=hz,seconds_per_tick_word=scale,'
        'tick=tick,unix=unix,monotonic_midpoint=(began+ended)/2); '
        'print(json.dumps(dict(player=p,guardian=g,native_clock=observed)),flush=True); '
        'reciprocal=struct.unpack(">f",struct.pack(">I",scale))[0]; '
        'assert clock_after==clock and hz==30 and math.isfinite(reciprocal) and abs(reciprocal-1/hz)<1e-6; '
        'uuid_after=c.query_string("uuid"); current_after=c.read("read32",c.read("read32",0x01abc8ac)+0x90); '
        'print(json.dumps(dict(stage="clock-tail-source",uuid=uuid_after,current=current_after)),file=sys.stderr,flush=True); '
        'assert uuid_after==r.UUID and current_after==8; '
        'player_after,owner_after=r.player_snapshot(c,g); '
        'print(json.dumps(dict(stage="clock-tail-owner",player=player_after,guardian=owner_after)),file=sys.stderr,flush=True); '
        'assert owner_after==g; '
        f'assert r.process_identity()==({args.pid},{args.start_ticks})']
    target = DOCKER + ['python3', '/run/tools/rpcs3_interaction_target.py',
        '--key', '25211add', '--index', '41', '--expected-config', '0x80d5e3bc', '--pid', str(args.pid)]
    try:
        if call('execution-user', DOCKER + ['id', '-u']).stdout.strip() != '0':
            raise RuntimeError('unexpected execution user')
        original_player = json.loads(call('spawn-owner', guard).stdout)
        # Resolve/import the existing guarded physics path outside Deploy time.
        physics = json.loads(call('spawn-physics-discovery', DOCKER + ['python3', CONTROL,
            'memory', 'actor', '--physics-component', 'auto']).stdout)
        if physics['physics']['owner'] != original_player['guardian']:
            raise RuntimeError('pre-deploy physics discovery changed the owned player')
        # Qualify the already-loaded A/B sources before consuming the ordinary
        # deployment/travel window. Pose is setup provenance, not frozen here.
        early_context = """import json,time
from pathlib import Path
import read_moon_capture as r
import moon_capture_filter_context as refs
import read_crota_volume_source as resources
from rpcs3_sensor_catalog import catalog
c=r.PineClient(28012);expected=(%d,%d)
assert r.process_identity()==expected;r.verify_peer(28012,expected[0]);assert c.query_string('uuid')==r.UUID
p,g=r.player_snapshot(c)
assert c.read('read32',c.read('read32',0x01abc8ac)+0x90)==8
out=Path(%r)
def retain(stage,**values):
 with out.with_suffix('.jsonl').open('a') as stream:stream.write(json.dumps(dict(stage=stage,time=time.time(),**values))+chr(10))
sensors=catalog(c)
context=refs.qualify_with_journal(c,sensors['sensors'],resources.resource,retain)
after,owner=r.player_snapshot(c,g)
retain('context-qualified',process=expected,guardian=g,player=p,player_after=after,context=context)
assert owner==g and r.process_identity()==expected
assert c.read('read32',c.read('read32',0x01abc8ac)+0x90)==8
with out.open('x') as stream:json.dump(context,stream,indent=2)
""" % (args.pid,args.start_ticks,GUEST+'/early-filter-context.json')
        call('early-filter-context', DOCKER + ['python3', '-c', early_context])
        # Disclosed player-only fixture before the event approach. No refresh
        # runs during the Filter measurement, and unknown limits refuse.
        call('player-vitality-inspect', DOCKER + ['python3', '/run/tools/rpcs3_vitality_assist.py',
            '--output', GUEST + '/native/vitality-inspect.json'])
        call('player-vitality-scale', DOCKER + ['python3', '/run/tools/rpcs3_vitality_assist.py',
            '--scale', '100', '--output', GUEST + '/native/vitality-scale.json'])
        deadline = now() + 120
        deploy = None
        pattern = re.compile(r'time=(\S+).*msg="public event deploy" instance=' +
                             re.escape(args.instance) + r' site=moon_world/1/25211add/pf_event_countdown_dropship\[0\] occurrence=(\d+)')
        poll = 0
        while now() < deadline:
            logs = call('deploy-poll-%03d' % poll,
                        ['docker', 'logs', '--since', '3m', '--tail', '120', SERVER])
            matches = pattern.findall(logs.stdout + logs.stderr)
            if matches:
                if len(matches) != 1 or int(matches[0][1]) <= 0:
                    raise RuntimeError('ambiguous ordinary deployment')
                deploy = datetime.fromisoformat(matches[0][0].replace('Z', '+00:00')).timestamp()
                break
            poll += 1
            sleep(1)
        if deploy is None or now() > deploy + 38:
            raise RuntimeError('deployment missing or already too late for this sequence')
        # The source-bound entity must also exist at the measured ground pose.
        # Wait at the admitted spawn, outside the landing region, during descent.
        sleep(max(0, deploy + 33 - now()))
        call('ground-owner', guard)
        first = None
        for index in range(17):
            if now() > deploy + 38:
                break
            result = call('ground-target-%02d' % index, target, tolerate_absent=True)
            if not result.returncode:
                first = json.loads(result.stdout)
                break
            sleep(1)
        if first is None:
            raise RuntimeError('no exact grounded entity within the bounded window')
        sleep(1)
        second = json.loads(call('ground-target-confirm', target).stdout)
        for value in (first, second):
            if not value['sensed_has_live_entity'] or any(abs(a-b) > 0.0001 for a, b in
                    zip(value['position'], [-297.29290771484375, -359.6213073730469, -0.5])):
                raise RuntimeError('source entity is not at the measured ground position')
        for key in ('entity_handle', 'entity_address', 'sensed_generation', 'position'):
            if first[key] != second[key]:
                raise RuntimeError('grounded entity changed; do not follow replacement')
        if now() > deploy + 40:
            raise RuntimeError('grounding left insufficient ordinary deployment time')
        # Actual004 qualified floor/contact pose, not a marker coordinate.
        # Use the existing actor writer once; all its physics/owner/writeback
        # guards remain enabled. No full route, repeated discovery or OCR dwell.
        before_hop = json.loads(call('known-floor-hop-owner', guard).stdout)
        if before_hop['guardian'] != original_player['guardian']:
            raise RuntimeError('owned player changed before known floor hop')
        player = before_hop['player']
        call('known-floor-direct-hop', DOCKER + ['python3', CONTROL, 'memory', 'actor',
            '--address', hex(player['address']), '--physics-component', 'auto',
            '--expect', *[str(x) for x in player['position']],
            '--expect-angles', *[str(x) for x in player['angles']],
            '--position', '-296.5524597167969', '-351.0046691894531', '-0.8623203635215759',
            '--angles', '4.630000114440918', '0',
            '--output', GUEST + '/native/known-floor-hop.json'])
        # Actual002 interior floor point; movement follows the actual current
        # heading. Longer bounded input covers multiple guest frames.
        ordinary_start = json.loads(call('ordinary-pulse-start', guard).stdout)
        qualified = False
        for step in range(2):
            current = json.loads(call('approach-current-%02d' % step, guard).stdout)
            if current['guardian'] != original_player['guardian']:
                raise RuntimeError('ordinary approach changed owner')
            position, yaw = current['player']['position'], current['player']['angles'][0]
            dx, dy = -296.6849060058594-position[0], -352.5979309082031-position[1]
            distance = math.hypot(dx,dy)
            if distance > .01:
                forward = dx*math.cos(yaw)+dy*math.sin(yaw)
                right = dx*math.sin(yaw)-dy*math.cos(yaw)
                magnitude = min(.65,max(.3,distance/2))
                try:
                    call('ordinary-feedback-pulse-%02d' % step, DOCKER+['python3',CONTROL,
                        'pad','stick','left','--x='+str(magnitude*right/distance),
                        '--y='+str(-magnitude*forward/distance),'--duration','0.4'])
                finally:
                    call('after-feedback-neutral-%02d' % step, DOCKER+['python3',CONTROL,'pad','set',
                        '--lx','128','--ly','128','--rx','128','--ry','128','--ttl-ms','1500'])
            sleep(.12)
            after_hop = json.loads(call('ordinary-arrival-%02d' % step, guard).stdout)
            start, end = [-296.38336181640625,-348.9523620605469],[-296.76953125,-353.63458251953125]
            segment = [end[i]-start[i] for i in range(2)]
            relative = [after_hop['player']['position'][i]-start[i] for i in range(2)]
            along = sum(relative[i]*segment[i] for i in range(2))/sum(v*v for v in segment)
            lateral = math.hypot(*(relative[i]-along*segment[i] for i in range(2)))
            if not -.04<=along<=1.04 or lateral>.35 or not -1.1<=after_hop['player']['position'][2]<=-.55:
                raise RuntimeError('ordinary approach left the measured supported corridor')
            attempt = ROOT / 'count-run006' / ('held-probe-%02d' % step)
            check = call('contact-qualification-%02d' % step, DOCKER+['python3',
                GUEST+'/source/qualify_moon_capture_filter.py','--character',hex(args.character),
                '--output-dir','/run/evidence/'+str(attempt.relative_to(ROOT))],tolerate_contact=True)
            if check.returncode == 0:
                shutil.copytree(attempt,ROOT/'count-run006/held001')
                qualified = True
                break
        (args.output/'navigation.json').write_text(json.dumps(dict(before=ordinary_start,after=after_hop,
            displacement_m=math.dist(ordinary_start['player']['position'],after_hop['player']['position']),
            source='Actual002 interior floor; actual heading-derived ordinary movement and positive contact, not coordinate tolerance.'),indent=2)+'\n')
        if not qualified:
            raise RuntimeError('ordinary contact is not ready after bounded physical approach')
        if after_hop['guardian'] != original_player['guardian']:
            raise RuntimeError('ordinary arrival changed the owned player before clock qualification')
        # Reuse the mandatory spawn wait and existing owner observations. This
        # is the scene clock, separate from the180s capture component countdown.
        first_clock, last_clock = original_player['native_clock'], after_hop['native_clock']
        if any(first_clock[key] != last_clock[key] for key in ('pointer', 'hz', 'seconds_per_tick_word')):
            raise RuntimeError('scene clock identity or scale changed during ordinary setup')
        wall = last_clock['monotonic_midpoint'] - first_clock['monotonic_midpoint']
        ticks = (last_clock['tick'] - first_clock['tick']) & 0xFFFFFFFF
        if wall <= 0 or ticks >= 0x80000000:
            raise RuntimeError('unsupported scene clock interval during ordinary setup')
        native_per_wall = ticks / first_clock['hz'] / wall
        (args.output / 'native-clock-qualification.json').write_text(json.dumps(dict(
            first=first_clock, last=last_clock, native_tick_delta=ticks,
            wall_seconds=wall, native_per_wall=native_per_wall,
            scope='Average over this owned spawn-to-arrival setup; not proof of sustained defense rate or future deadline margin. No added warmup or deadline change.'
        ), indent=2) + '\n')
        if native_per_wall <= .75:
            raise RuntimeError('current loaded scene clock is too slow for the existing180/240 timing margin; no Ghost')
        prompt = args.output / 'prompt-before-Ghost-original.png'
        guest_prompt = '/run/evidence/' + str(prompt.relative_to(ROOT))
        call('prompt-original', DOCKER + ['python3', CONTROL, 'screenshot', guest_prompt, '--full-screen'])
        derived = args.output / 'prompt-OCR-derived.png'
        Image.open(prompt).crop((595, 527, 780, 567)).resize((740, 160)).save(derived)
        text = call('prompt-OCR', ['tesseract', str(derived), 'stdout', '--psm', '7'], timeout=5).stdout
        # This font's D is read as B or P in human-reviewed positive originals.
        # The complete remaining label and its fixed region are still required.
        if not re.search(r'\b[bdp]eploy\s*ghost\b', text, re.IGNORECASE):
            raise RuntimeError('visible Deploy Ghost prompt was not recognized; no Square follows')
        remaining = deploy + 60 - now()
        (args.output / 'pre-Ghost-time-budget.json').write_text(json.dumps(dict(
            deployed_at=deploy, observed_at=now(), original_deadline=deploy + 60,
            remaining_seconds=remaining, minimum_remaining=15,
            limit='Original ordinary Deploy deadline only; no extension or injected acknowledgement.'
        ), indent=2) + '\n')
        if remaining < 15:
            raise RuntimeError('fewer than15s remain for ordinary Ghost; no Square or field request')
        call('ordinary-Ghost', DOCKER + ['python3', CONTROL, 'pad', 'press', 'square', '--duration', '2'])
        # Wait only on reads after the one real Ghost input. A coherent prior
        # held latch is setup, never permission to reissue input or move away.
        release_deadline=time.monotonic()+4
        release_index=0
        while True:
            path='post-Ghost-release-%02d.json'%release_index;release_index+=1
            result=call('ordinary-release-%02d'%release_index,DOCKER+['python3',
                GUEST+'/source/P09-count-read-outside002.py','--released-only',
                '--qualification',GUEST+'/held001/qualification.json','--binding',GUEST+'/held001/binding.json',
                '--held-baseline',GUEST+'/held001/held-native.json','--output',GUEST+'/'+path])
            applied=json.loads((ROOT/'count-run006'/path).read_text())
            if applied['ordinary_release_applied']:break
            if time.monotonic()>=release_deadline:
                raise RuntimeError('ordinary Ghost release not applied; no repeated input or Count')
            time.sleep(.1)
        # Ordinary movement only. The reused capture reader must report actual
        # raw/effective mask0, rate0 and unchanged native remaining before Count.
        outside = None
        for step in range(17):
            output=GUEST+'/outside-%02d.json'%step
            command=DOCKER+['python3',GUEST+'/source/P09-count-read-outside002.py',
                '--qualification',GUEST+'/held001/qualification.json',
                '--binding',GUEST+'/held001/binding.json','--held-baseline',GUEST+'/held001/held-native.json',
                '--output',output]
            observed=call('outside-read-%02d'%step,command,tolerate_outside=True)
            if observed.returncode==0:
                outside=json.loads((ROOT/'count-run006'/('outside-%02d.json'%step)).read_text())
                confirm=GUEST+'/outside-confirm.json'
                call('outside-confirm',DOCKER+['python3',GUEST+'/source/P09-count-read-outside002.py',
                    '--qualification',GUEST+'/held001/qualification.json',
                    '--binding',GUEST+'/held001/binding.json','--held-baseline',GUEST+'/held001/held-native.json',
                    '--output',confirm])
                later=json.loads((ROOT/'count-run006/outside-confirm.json').read_text())
                if (outside['component_handle']!=later['component_handle'] or outside['component_header']!=later['component_header'] or any(outside['target'][key]!=later['target'][key] for key in ('entity_handle','entity_address','sensed_generation','position')) or
                    outside['native']['remaining_fixed']!=later['native']['remaining_fixed']):
                    raise RuntimeError('outside source/capture remaining changed across confirmation')
                break
            refused=json.loads((ROOT/'count-run006'/('outside-%02d.refusal.json'%step)).read_text())
            if (refused['error']!="RuntimeError('actual capture is not outside at empty rate0')" or
                not refused.get('observation') or not refused.get('tail') or 'error' in refused['tail']):
                raise RuntimeError('outside read was not a qualified occupied observation')
            current=json.loads(call('exit-current-%02d'%step,guard).stdout)
            if current['guardian']!=original_player['guardian']:
                raise RuntimeError('outside movement changed owned player')
            position,yaw=current['player']['position'],current['player']['angles'][0]
            center=applied['target']['position']
            dx,dy=position[0]-center[0],position[1]-center[1]
            distance=math.hypot(dx,dy)
            if step==16 or not 1<distance<25:
                raise RuntimeError('no ordinary empty capture in bounded measured corridor; no Count')
            forward=dx*math.cos(yaw)+dy*math.sin(yaw);right=dx*math.sin(yaw)-dy*math.cos(yaw)
            try:
                call('exit-pulse-%02d'%step,DOCKER+['python3',CONTROL,'pad','stick','left',
                    '--x='+str(.7*right/distance),'--y='+str(-.7*forward/distance),'--duration','1.2'])
            finally:
                call('exit-neutral-%02d'%step,DOCKER+['python3',CONTROL,'pad','set',
                    '--lx','128','--ly','128','--rx','128','--ry','128','--ttl-ms','1500'])
            after=json.loads(call('exit-after-%02d'%step,guard).stdout)
            displacement=math.dist(position,after['player']['position'])
            if displacement>6 or not -1.1<=after['player']['position'][2]<=-.55:
                raise RuntimeError('ordinary exit changed supported floor/pose; no Count')
        if outside is None:
            raise RuntimeError('outside capture never qualified; no Count')
        (args.output / 'completed.json').write_text(json.dumps(dict(deploy=deploy,
            finished=now(), limit='Await original video, wire and native review.'), indent=2) + '\n')
    except BaseException as error:
        (args.output / 'failure.json').write_text(json.dumps(dict(phase=phase, time=now(),
            error=repr(error), limit='No automatic retry or uncertain restoration.'), indent=2) + '\n')
        raise


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--character', type=lambda value: int(value, 0), required=True)
    parser.add_argument('--pid', type=int, required=True)
    parser.add_argument('--start-ticks', type=int, required=True)
    parser.add_argument('--instance', required=True)
    parser.add_argument('--session', required=True)
    parser.add_argument('--output', type=Path, required=True)
    execute(parser.parse_args())
