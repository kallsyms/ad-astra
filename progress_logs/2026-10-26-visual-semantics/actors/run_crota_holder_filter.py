#!/usr/bin/env python3
"""One exact holder Filter control/treatment/restore using existing host transport."""
import argparse
import copy
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import time
import traceback
import re

import run_lair_player_reference as common
import read_crota_volume_source as volume

ROOT, HOST, CLIENT, SERVER = common.ROOT, common.HOST, common.CLIENT, common.SERVER
OUT = ROOT / 'probe/holder-filter001'
BINARY = '024f7e98daf04689fe5cfc8e8c3fc1552f3d863160ac31faae3e31cac66491d2'
IDENTITY = common.IDENTITY
import read_crota_holder_filter as holder
REFERENCE = dict(Registry=0xf72adf7f, Family=33, Index=94)
NULL = dict(Registry=0x811c9dc5, Family=-1, Index=-1)
ORIGINAL = dict(Unknown00=False, Unknown04=0, Filter=REFERENCE, Targets=None)


class SetupNotReady(RuntimeError):
    """No field request; a qualified owned life may settle without teardown."""


def held_observation(value):
    held = copy.deepcopy(value['after'])
    for name in ('player', 'camera', 'filter', 'other_authority_pending'):
        held.pop(name, None)
    held['volume'] = volume.stable_observation(held['volume'])
    held['filter'] = {name: value['after']['filter'][name] for name in
                      ('header', 'sensor_link', 'cache_words')}
    held['holder'] = holder.stable_holder(held['holder'])
    return held


def execute(session, request, guard, measure, await_native, qualify, record_cleanup):
    qualify()  # Fresh post-recording Shielded and native/pose brackets first.
    captured = request('capture-original', 'capture')
    baseline = copy.deepcopy(captured['baseline'])
    identity = {name: captured[name] for name in IDENTITY}
    if identity['session_id'] != session or identity['catalog'] != 'crotas-end' or identity['current']['Index'] != 0:
        raise RuntimeError('wrong owned Crota admission')
    if baseline['holder'] != ORIGINAL:
        raise RuntimeError('authored holder baseline changed')
    expected = copy.deepcopy(ORIGINAL)
    known_write, uncertain = False, False

    def check(result):
        if any(result[name] != value for name, value in identity.items()):
            raise RuntimeError('owned admission/current/character changed')
        if any(result['before'][name] != baseline[name] for name in ('retained', 'effective', 'filter', 'lifetime')):
            raise RuntimeError('held complete player, holder or lifetime authority changed')
        if result['before']['holder'] != expected:
            raise RuntimeError('before-filter differs from last completed write')

    try:
        for label, inside in [('A-reference-control', False), ('B-null-filter', True), ('C-reference-restored', False)]:
            guard(expected['Filter'] == NULL, True)
            uncertain = True
            result = request(label, 'publish', inside)
            uncertain, known_write = False, True
            check(result)
            wanted = copy.deepcopy(ORIGINAL)
            wanted['Filter'] = copy.deepcopy(NULL if inside else REFERENCE)
            if result['committed'] != wanted:
                raise RuntimeError('completed write changed more than holder Filter')
            expected = wanted
            await_native(label, inside, True)
            measure(label, inside, True)
        return dict(identity=identity, original=ORIGINAL,
                    scope='Sole fixed holder Filter reference. Original wire/native/Shielded images decide result; no automatic visual acceptance.')
    finally:
        cleanup = dict(required=known_write or uncertain, publication_uncertain=uncertain, wrote=False)
        try:
            if known_write and not uncertain:
                guard(None, False)
                uncertain = True
                result = request('cleanup-authored-original', 'restore')
                uncertain = False
                cleanup.update(wrote=True, result=result)
                check(result)
                if result['committed'] != ORIGINAL:
                    raise RuntimeError('full authored filter not restored')
                await_native('cleanup-original', False, False)
                cleanup['native_original_ready'] = True
                measure('Z-authored-original', False, False)
            cleanup['publication_uncertain'] = uncertain
        except BaseException as error:
            cleanup.update(error=repr(error), publication_uncertain=uncertain)
            raise
        finally:
            record_cleanup(cleanup)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--session', required=True)
    parser.add_argument('--qualification', required=True, type=Path)
    parser.add_argument('--case', default='case001')
    args = parser.parse_args()
    qualification = json.loads(args.qualification.read_text())
    if not qualification['qualified'] or not qualification['ready'] or qualification['expected_inside']:
        raise RuntimeError('fresh exact Inside false native qualification required')
    if re.fullmatch(r'case[0-9]{3}', args.case) is None:
        parser.error('unique caseNNN evidence subdirectory required')
    case = OUT / args.case
    case.mkdir(exist_ok=False)
    identity, held_native, measured_pose = None, None, None
    index = 0
    publication_started = False

    def request(label, action, inside=None):
        nonlocal identity, publication_started
        item = dict(scope='activity', domain='holder_filter', expected_session_id=args.session,
                    catalog='crotas-end', registry=0xF72ADF7F, family=24, sensor_name='ho_invulnerable',
                    baseline_id='HOLDER001-' + args.case + '-original', case_id='HOLDER001-' + args.case + '-' + label, action=action)
        if inside is not None:
            item.update(field='/Filter', value=NULL if inside else REFERENCE)
        path = case / (label + '-receipt.json')
        if action in ('publish', 'restore'):
            publication_started = True
        with path.open('x') as output:
            process = subprocess.run([sys.executable, str(ROOT / 'tools/probe_request.py')],
                                     input=json.dumps(item), text=True, stdout=output, stderr=subprocess.PIPE, timeout=28)
        if process.returncode:
            raise RuntimeError('publication refused/uncertain, no retry: ' + process.stderr)
        receipt = json.loads(path.read_text())
        if receipt['binary_sha256'] != BINARY or receipt['status'] not in ('written', 'observed'):
            raise RuntimeError('wrong serving binary or unsuccessful receipt')
        result = receipt['result']
        current = {name: result[name] for name in IDENTITY}
        if identity is None:
            identity = current
        if current != identity or current['current']['Index'] != 0:
            raise RuntimeError('actual owned admission/current changed')
        return result

    def observe(label, inside, measured):
        nonlocal index, held_native
        directory = case / f'native-{index:03d}-{label}'
        index += 1
        directory.mkdir()
        path = directory / 'observation.json'
        process = common.docker(['python3', '/run/evidence/tools/read_crota_holder_filter.py',
                                 '--pid', str(qualification['pid']), '--start-ticks', str(qualification['start_ticks']),
                                 '--guardian', str(qualification['guardian']), '--character', '0x' + qualification['character'],
                                 '--inside', str(int(inside or False)), '--output', common.guest(path)])
        value = json.loads(path.read_text())  # Rejected actual observations are retained before raising.
        if process.returncode or not value['qualified']:
            raise RuntimeError('native source/owner qualification refused: ' + str(value.get('refusal')))
        held = held_observation(value)
        if held_native is not None:
            if held != held_native:
                raise RuntimeError('held source, volume/contact metadata, player or other F33 fields changed')
        if measured:
            for observation in value['observations']:
                if any(observation['player'][name] != measured_pose[name]
                       for name in ('address', 'position', 'angles', 'quaternion')):
                    raise RuntimeError('measured pose changed; actual tuples retained')
        ready = value['ready'] if inside is not None else not value['after']['filter']['pending']
        return value, ready

    def guard(inside, measured):
        value, ready = observe('guard', inside, measured)
        if not ready:
            if measured_pose is None and not publication_started:
                raise SetupNotReady('coherent owned pre-treatment state is not yet ready')
            raise RuntimeError('prepublication native state unready')
        return value

    def await_native(label, inside, measured):
        return common.await_ready(observe, time.monotonic, time.sleep, label, inside, measured)

    def measure(label, inside, measured):
        folder = case / label
        folder.mkdir()
        images = []
        for suffix, delay in [('00', .3), ('01', 1.2)]:
            time.sleep(delay)
            before = guard(inside, measured)
            path = folder / ('original-' + suffix + '.png')
            process = common.docker(['python3', '/run/tools/rpcs3ctl.py', 'screenshot', common.guest(path), '--full-screen'])
            if process.returncode:
                raise RuntimeError('original image capture failed')
            after = guard(inside, measured)
            (folder / ('brackets-' + suffix + '.json')).write_text(json.dumps([before, after], indent=2) + '\n')
            images.append(path)
        return images[-1], after

    def qualify():
        nonlocal measured_pose, held_native
        for attempt in range(6):
            try:
                path, value = measure(f'S-setup-{attempt:02d}', False, False)
            except SetupNotReady:
                time.sleep(.2)
                continue
            brackets = []
            for suffix in ('00', '01'):
                brackets.extend(json.loads((path.parent / ('brackets-' + suffix + '.json')).read_text()))
            native = [held_observation(bracket) for bracket in brackets]
            if any(item != native[0] for item in native):
                print(json.dumps(dict(stage='setup-contact-metadata-unsettled', image=str(path))), flush=True)
                continue
            poses = [observation['player'] for bracket in brackets for observation in bracket['observations']]
            velocities = [observation['camera']['velocity'] for bracket in brackets for observation in bracket['observations']]
            stable = (all(all(pose[name] == poses[0][name] for name in ('address', 'position', 'angles', 'quaternion')) for pose in poses)
                      and all(sum(axis * axis for axis in velocity) < .01 for velocity in velocities))
            if not stable:
                continue
            print(json.dumps(dict(stage='review-positive-Shielded', image=str(path), sha256=hashlib.sha256(path.read_bytes()).hexdigest())), flush=True)
            try:
                acknowledgment = input().strip()
            except EOFError as error:
                raise SetupNotReady('confirmation transport closed before any field request') from error
            if acknowledgment != 'positive':
                raise SetupNotReady('fresh direct Shielded positive not confirmed; no field request')
            fresh = guard(False, False)
            final = fresh['after']['player']
            if held_observation(fresh) != native[0] or any(final[name] != poses[0][name] for name in ('address', 'position', 'angles', 'quaternion')):
                continue
            measured_pose = copy.deepcopy(final)
            held_native = held_observation(fresh)
            (case / 'measured-baseline.json').write_text(json.dumps(fresh, indent=2) + '\n')
            return
        raise SetupNotReady('bounded post-recording setup did not settle; no field requests')

    status = dict(status='failed', session=args.session)
    try:
        result = execute(args.session, request, guard, measure, await_native, qualify,
                         lambda value: (case / 'authority-cleanup.json').write_text(json.dumps(value, indent=2) + '\n'))
        status.update(status='completed', result=result)
        (case / 'completed.json').write_text(json.dumps(result, indent=2) + '\n')
    except SetupNotReady as error:
        if publication_started:
            raise RuntimeError('setup-only refusal occurred after publication') from error
        status.update(status='setup_not_ready', error=repr(error), time=time.time(), runtime_preserved=True)
        (case / 'setup-not-ready.json').write_text(json.dumps(status, indent=2) + '\n')
    except BaseException as error:
        status.update(error=repr(error), traceback=traceback.format_exc(), time=time.time())
        (case / 'failure.json').write_text(json.dumps(status, indent=2) + '\n')
        raise
    finally:
        if status['status'] == 'setup_not_ready' and not publication_started:
            (case / 'healthy-setup-continuation.json').write_text(json.dumps(status, indent=2) + '\n')
            print(json.dumps(dict(status='setup_not_ready', runtime_preserved=True, publication_started=False)), flush=True)
        else:
            commands = [['docker', 'exec', '-e', 'DISPLAY=:99', '-e', 'XDG_CONFIG_HOME=/run/client',
                         '-e', 'RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log', CLIENT,
                         'python3', '/run/tools/rpcs3ctl.py', 'stop'], ['docker', 'stop', SERVER],
                        [sys.executable, str(ROOT / 'tools/record_local_docker.py'), 'finish', '--metadata',
                         str(OUT / 'recording001.json'), '--output', str(ROOT / 'client' / (OUT.name + '-original.mp4'))],
                        ['docker', 'stop', CLIENT]]
            status['teardown'] = []
            for command in commands:
                result = subprocess.run(command, capture_output=True, text=True)
                status['teardown'].append(dict(command=command, code=result.returncode, stdout=result.stdout, stderr=result.stderr))
            fixture = json.loads((OUT / 'fixture-launcher.json').read_text())
            for name, expected in fixture['launchers'].items():
                path = HOST / name
                if hashlib.sha256(path.read_bytes()).hexdigest() != expected['after']:
                    raise RuntimeError('owned launcher changed before restoration: ' + name)
                (OUT / (name + '.closed')).write_bytes(path.read_bytes())
                path.write_bytes((OUT / (name + '.baseline')).read_bytes())
                if hashlib.sha256(path.read_bytes()).hexdigest() != expected['before']:
                    raise RuntimeError('owned launcher restoration differs')
            status['baseline_DB_sha256'] = hashlib.sha256((HOST / 'server/server.sqlite').read_bytes()).hexdigest()
            if status['baseline_DB_sha256'] != '380c4073acf966154d2d75dba9fe03954526415df6143dc7d362aca8ba3ef0ab':
                raise RuntimeError('immutable source DB changed')
            (OUT / 'automatic-closure.json').write_text(json.dumps(status, indent=2) + '\n')
            print(json.dumps(dict(status=status['status'], teardown_codes=[row['code'] for row in status['teardown']])), flush=True)


if __name__ == '__main__':
    main()
