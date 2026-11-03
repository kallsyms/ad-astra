#!/usr/bin/env python3
"""One disclosed single-Shank lifecycle observation; no vitality/counter writes."""
import argparse
import copy
import json
from pathlib import Path
import subprocess
import time


ROOT = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001')
OUT = ROOT / 'probe/b8-shank-retirement001'
GUEST = '/run/evidence/probe/b8-shank-retirement001'
CLIENT = 'd1-visual-semantics-actors-20261026-client'
EXEC = ['docker', 'exec', '-e', 'DISPLAY=:99', '-e',
        'RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log', '-e',
        'XDG_CONFIG_HOME=/run/client', CLIENT, 'python3']
BINARY = '503f862fd7da3ac066a1bcf5acdd4693996753c25bec7782ea494eda28e9bc9d'
TRACE = ROOT / 'server/traces-build8-retirement001/decrypted_bap.jsonl'
INITIAL_ACTOR = dict(Generation=1, Unknown04=0, Unknown05=0, Enabled=True,
                     Route=None, Commands=None, Passengers=None)


def check_original_life(context, observed):
    """Keep allocation association separate from retirement and visible death."""
    for side in ('context_before', 'context_after'):
        actual = observed[side]
        if (actual['pid'], actual['starttime'], actual['guardian'], actual['current']) != (
                context['pid'], context['starttime'], context['guardian'], 152):
            raise RuntimeError('player/process/scene lifetime changed')
    for index, binding in observed['bindings'].items():
        if binding['native_generation'] != 1:
            raise RuntimeError('unexpected controller generation change')
        if index != '28' and binding['bound']:
            raise RuntimeError('a peer allocated during the original lifecycle')
    binding = observed['bindings']['28']
    baseline = context['binding']
    if (binding['resource_header_words'] != baseline['resource_header_words']
            or binding['sensor']['resource_handle'] != baseline['sensor']['resource_handle']
            or binding['raw_controller_byte_14c'] not in (0, 1)):
        raise RuntimeError('controller identity or Boolean domain changed')
    handle = binding['bound_actor_handle']
    if handle not in (baseline['bound_actor_handle'], 'ffffffff'):
        raise RuntimeError('replacement allocation; stop original attribution')
    owner = binding.get('entity_owner')
    if owner not in (baseline['entity_owner'], 'ffffffff', None):
        raise RuntimeError('replacement entity; stop original attribution')
    if not binding['bound']:
        if handle != 'ffffffff':
            raise RuntimeError('inconsistent unbound record')
        association = 'controller-explicitly-unbound'
    elif owner in (None, 'ffffffff'):
        association = 'same-allocation-without-live-entity'
    else:
        association = 'same-bound-allocation'
    return dict(association=association, retired_latch=binding['raw_controller_byte_14c'],
                allocation_handle=handle, entity_owner=owner, death_inferred=False)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('mode', choices=('prepare', 'prepare-resume', 'window', 'newlife'))
    parser.add_argument('--pid', type=int)
    parser.add_argument('--start-ticks', type=int)
    parser.add_argument('--guardian', type=lambda value: int(value, 0))
    parser.add_argument('--session')
    args = parser.parse_args()
    preparing = args.mode in ('prepare', 'prepare-resume')
    if preparing:
        if not args.pid or not args.start_ticks or not args.guardian or not args.session:
            parser.error('fresh owned PID, guardian and session required')
        (OUT / args.mode).mkdir(exist_ok=False)
        context = dict(pid=args.pid, starttime=args.start_ticks,
                       guardian=args.guardian, session=args.session)
        if args.mode == 'prepare-resume':
            prior = json.loads((OUT / 'admission-qualification.json').read_text())
            context['admission'] = prior['admission']
            if context['admission']['session_id'] != args.session:
                raise RuntimeError('qualified admission belongs to another session')
    else:
        context = json.loads((OUT / 'context.json').read_text())
    common = ['--pid', str(context['pid']), '--guardian', str(context['guardian'])]

    def run(command, label, required=True, timeout=60):
        with (OUT / (label + '.stdout')).open('x') as stream:
            result = subprocess.run(command, stdout=stream, stderr=subprocess.STDOUT, timeout=timeout)
        if required and result.returncode:
            raise RuntimeError(label + ' failed; no automatic retry')
        return result.returncode

    def request(action, case, baseline, *, actor=False, field=None, value=None):
        item = dict(case_id=case, action=action, scope='activity',
                    domain='actor' if actor else 'objective', expected_session_id=context['session'],
                    catalog='devils-lair', registry=0x4C63792C if actor else 0x3C3EC728,
                    family=2 if actor else 32,
                    sensor_name='sq_objective_fallen01d__shank01' if actor else 'phase02.po_repel_fallen01',
                    baseline_id=baseline)
        if action == 'prepare_encounter':
            item['parameters'] = dict(fixture='refinery_shanks_1c_disabled')
        if action == 'restart_actor':
            item['parameters'] = dict(expected_actor_generation=1)
        if field is not None:
            if action != 'publish' or field != '/Enabled' or value is not True:
                raise RuntimeError('only existing enable setup is allowed')
            item.update(field=field, value=value)
        completed = subprocess.run(['python3', str(ROOT / 'tools/probe_request.py')],
            input=json.dumps(item), text=True, capture_output=True, timeout=28)
        with (OUT / (case + '.json')).open('x') as stream:
            stream.write(completed.stdout)
        if completed.returncode:
            raise RuntimeError('request refused/uncertain; no retry: ' + completed.stderr)
        receipt = json.loads(completed.stdout)
        if receipt['status'] not in ('observed', 'written') or receipt['binary_sha256'] != BINARY:
            raise RuntimeError('receipt or binary identity differs')
        result = receipt['result']
        if (result['session_id'] != context['session'] or result['current']['Index'] != 152
                or result['character_key'] != '200000000ef35ec8' or result['catalog'] != 'devils-lair'):
            raise RuntimeError('admission changed')
        keys = ('session_id', 'activity', 'generation', 'occurrence', 'epoch', 'current', 'character_key', 'catalog')
        admission = {key: result[key] for key in keys}
        if 'admission' not in context:
            if action != 'capture' or actor:
                raise RuntimeError('first exact admission must be a qualified read-only anchor')
            context['admission'] = admission
        elif admission != context['admission']:
            raise RuntimeError('exact observed admission tuple changed')
        if action == 'prepare_encounter' and not result['game_snapshot_unchanged']:
            raise RuntimeError('fixture changed the original game snapshot')
        return result

    def observe(label):
        run(EXEC + ['/run/evidence/tools/read_shank_generations.py', *common,
                    '--output', GUEST + '/' + label + '.json'], label)
        observed = json.loads((OUT / (label + '.json')).read_text())
        for side in ('context_before', 'context_after'):
            actual = observed[side]
            if (actual['pid'], actual['starttime'], actual['guardian'], actual['current']) != (
                    context['pid'], context['starttime'], context['guardian'], 152):
                raise RuntimeError('owned process/player/scene changed during observation')
        return observed

    def screenshot(label):
        run(EXEC + ['/run/tools/rpcs3ctl.py', 'screenshot', GUEST + '/' + label + '.png',
                    '--full-screen'], label + '-screen')

    def aim(label, seconds, owner):
        return run(['python3', str(ROOT / 'tools/aim_local_docker.py'), '--host', 'a3950x',
            '--container', CLIENT, '--control', '/run/tools/rpcs3ctl.py', '--trace', str(TRACE),
            '--selector', '08d0e0f7df0f1087ba8ba80f', '--bubble', '152', '--owner', str(int(owner, 16)),
            '--definition', '80cd0482', '--height', '0.4', '--fire-seconds', str(seconds),
            '--output-dir', str(ROOT / 'aim' / ('retirement001-' + label))],
            label, required=False, timeout=20)

    def body(label):
        # Read only while the original full allocation/entity association is
        # still valid. Missing/expired components stop attacks, not the guard.
        status = run(EXEC + ['/run/tools/rpcs3_enemy_vitality.py',
            '--entity-tag', '/run/evidence/source-tags/b6-shank/80cd0482_ref-80800734_type-10_subtype-00.bin',
            '--damage-tag', '/run/evidence/source-tags/b6-shank/80cd0489_ref-80800861_type-10_subtype-00.bin',
            '--owner', '0x' + context['binding']['entity_owner'], '--pid', str(context['pid'])],
            label, required=False)
        if status:
            return None
        value = json.loads((OUT / (label + '.stdout')).read_text())
        return value['observation']['words'][value['contract']['body']]

    def policy(label):
        state = request('inspect', 'RET-' + label.upper(), 'RET-' + label)
        if state['states']['4c63792c:2:28'] != INITIAL_ACTOR:
            raise RuntimeError('selected actor authority changed during original life')
        selected = {key: value for key, value in state['states'].items()
                    if int(key.split(':')[1]) in (1, 2, 4, 22, 63)}
        if selected != context['held_authority']:
            raise RuntimeError('actor/device/parent policy changed; stop attribution')
        return state

    if preparing:
        if args.mode == 'prepare':
            run(['python3', str(ROOT / 'tools/route_local_docker.py'), 'replay',
                str(ROOT / 'tools/f1-observation-central-floor.json'), '--host', 'a3950x',
                '--container', CLIENT, '--display', ':99', '--control', '/run/tools/rpcs3ctl.py',
                '--trace', str(TRACE), '--output-dir', str(ROOT / 'routes/retirement001-central-floor')], 'central-floor')
            run(EXEC + ['/run/tools/rpcs3ctl.py', 'pad', 'stick', 'left', '--x', '0.3',
                        '--y', '0', '--duration', '0.25'], 'input-before-setup')
            anchor = 'RET-anchor-001'
            request('capture', 'RET-ANCHOR-CAPTURE-001', anchor)
        else:
            fresh = observe('resume-floor-qualification')
            position = fresh['context_after']['player']['position']
            known = (38.08268356323242, -127.2896728515625, 4.686999320983887)
            if any(abs(a - b) > .2 for a, b in zip(position, known)):
                raise RuntimeError('qualified floor changed; no route or field retry')
            anchor = 'RET-anchor-002'
            request('capture', 'RET-ANCHOR-CAPTURE-002', anchor)
        request('prepare_encounter', 'RET-DISCLOSED-SETUP-001', anchor)
        cold = observe('cold-setup')
        if any(row['bound'] or row['native_generation'] != 1 for row in cold['bindings'].values()):
            raise RuntimeError('disabled fixture is not cold generation 1')
        request('capture', 'RET-ACTOR-SETUP-CAPTURE-001', 'RET-setup-001', actor=True)
        request('publish', 'RET-SOURCE28-ENABLE-SETUP-001', 'RET-setup-001', actor=True, field='/Enabled', value=True)
        for index in range(20):
            observed = observe(f'warm-approach-{index:02d}')
            row = observed['bindings']['28']
            if row['native_generation'] != 1 or any(r['bound'] for k, r in observed['bindings'].items() if k != '28'):
                raise RuntimeError('fixture generation/peer changed')
            if row['bound'] and row.get('entity_owner') not in (None, 'ffffffff') and row['position'][1] < -105:
                break
            time.sleep(1)
        else:
            raise RuntimeError('source actor did not reach the qualified room')
        if row['raw_controller_byte_14c'] != 0 or aim('aim-alive', 0, row['entity_owner']):
            raise RuntimeError('live baseline or guarded aim failed')
        time.sleep(2)
        observed = observe('alive-baseline')
        row = observed['bindings']['28']
        if not row['bound'] or row.get('entity_owner') in (None, 'ffffffff') or row['raw_controller_byte_14c']:
            raise RuntimeError('live baseline changed before the original window')
        context.update(starttime=observed['context_before']['starttime'], binding=row)
        state = request('inspect', 'RET-AUTHORITY-ALIVE-001', 'RET-authority-alive')
        if state['states']['4c63792c:2:28'] != INITIAL_ACTOR:
            raise RuntimeError('initial actor authority differs from the held fixture')
        context['held_authority'] = {key: value for key, value in state['states'].items()
                    if int(key.split(':')[1]) in (1, 2, 4, 22, 63)}
        check_original_life(context, observed)
        screenshot('A-alive')
        with (OUT / 'context.json').open('x') as stream:
            json.dump(context, stream, indent=2)
            stream.write('\n')
        print('Prepared exact live source28; review original A-alive before window.')
        return

    if args.mode == 'window':
        (OUT / 'window').mkdir(exist_ok=False)
        policy('policy-before-window')
        video_args = EXEC[:-1] + ['ffmpeg', '-nostdin', '-n', '-f', 'x11grab', '-framerate', '15',
            '-video_size', '1280x720', '-i', ':99', '-t', '75', '-c:v', 'libx264', '-preset',
            'ultrafast', '-crf', '23', '-pix_fmt', 'yuv420p', GUEST + '/original-lifecycle.mp4']
        with (OUT / 'video.stdout').open('x') as stream:
            video = subprocess.Popen(video_args, stdout=stream, stderr=subprocess.STDOUT)
        started = time.time()
        events = []
        reason = 'bounded-damage-limit'
        journal = (OUT / 'lifecycle-events.jsonl').open('x')

        def event(value):
            events.append(value)
            journal.write(json.dumps(value) + '\n')
            journal.flush()

        for index in range(12):
            if time.time() - started >= 40:
                break
            observed = observe(f'damage-{index:02d}-before')
            state = check_original_life(context, observed)
            event(dict(time=time.time(), phase='before-shot', shot=index, state=state))
            if state['association'] != 'same-bound-allocation' or state['retired_latch']:
                reason = 'allocation-or-latch-transition'
                break
            policy(f'policy-before-shot-{index:02d}')
            remaining = body(f'body-{index:02d}-before')
            if remaining is None or remaining & 0x7FFFFFFF == 0:
                reason = 'bound-body-depleted-or-read-unavailable'
                break
            run(EXEC + ['/run/tools/rpcs3_weapon_ammo.py', '--pid', str(context['pid'])], f'ammo-{index:02d}-before')
            status = aim(f'ordinary-shot-{index:02d}', 0.12, context['binding']['entity_owner'])
            run(EXEC + ['/run/tools/rpcs3_weapon_ammo.py', '--pid', str(context['pid'])], f'ammo-{index:02d}-after')
            screenshot(f'shot-{index:02d}-after')
            observed = observe(f'damage-{index:02d}-after')
            state = check_original_life(context, observed)
            event(dict(time=time.time(), phase='after-shot', shot=index, helper_exit=status, state=state))
            if status or state['association'] != 'same-bound-allocation' or state['retired_latch']:
                reason = 'input-ended-or-allocation-latch-transition'
                break
            remaining = body(f'body-{index:02d}-after')
            if remaining is None or remaining & 0x7FFFFFFF == 0:
                reason = 'bound-body-depleted-or-read-unavailable'
                break
        cleanup_started = time.time()
        for index in range(15):
            if time.time() - cleanup_started >= 30:
                break
            observed = observe(f'cleanup-{index:02d}')
            state = check_original_life(context, observed)
            event(dict(time=time.time(), phase='passive-cleanup', sample=index, state=state))
            if index in (0, 3, 7, 14):
                screenshot(f'cleanup-{index:02d}')
            time.sleep(.5)
        policy('policy-after-window')
        journal.close()
        # Freeze the original lifecycle window before a separately requested new life.
        video.wait(timeout=max(1, 90 - (time.time() - started)))
        with (OUT / 'original-window-frozen.json').open('x') as stream:
            json.dump(dict(started=started, ended=time.time(), damage_stop_reason=reason,
                           events=events, original_identity=context['binding'],
                           new_life_requested=False, death_inferred_from_latch=False), stream, indent=2)
            stream.write('\n')
        print('Original lifecycle window frozen; classify visuals/terminals separately.')
        return

    if not (OUT / 'original-window-frozen.json').exists():
        raise RuntimeError('freeze original lifecycle observations before any new life')
    policy('policy-before-newlife')
    request('capture', 'RET-NEWLIFE-CAPTURE-001', 'RET-newlife-001', actor=True)
    restart = request('restart_actor', 'RET-ORDINARY-NEWLIFE-001', 'RET-newlife-001', actor=True)
    for index in range(20):
        observed = observe(f'newlife-{index:02d}')
        row = observed['bindings']['28']
        if row['native_generation'] not in (1, 2) or any(r['bound'] or r['native_generation'] != 1
                                               for k, r in observed['bindings'].items() if k != '28'):
            raise RuntimeError('new life or peers differ from ordinary restart')
        if (row['native_generation'] == 2 and row['bound']
                and row.get('entity_owner') not in (None, 'ffffffff', context['binding']['entity_owner'])
                and row['bound_actor_handle'] != context['binding']['bound_actor_handle']
                and row['position'][1] < -105):
            break
        time.sleep(1)
    else:
        raise RuntimeError('no source-qualified new live allocation')
    screenshot('E-new-life')
    with (OUT / 'new-life.json').open('x') as stream:
        json.dump(dict(restart=restart, native=observed, same_actor_revival=False), stream, indent=2)
        stream.write('\n')
    print('Separate ordinary new life observed; close owned runtime before analysis.')


if __name__ == '__main__':
    main()
