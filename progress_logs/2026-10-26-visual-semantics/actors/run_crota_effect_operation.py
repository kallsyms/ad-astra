#!/usr/bin/env python3
"""One fixed-Identifier effect Operation contrast using existing transport and closure."""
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
OUT = ROOT / 'probe/effect-operation001'
BINARY = '70ca6be4da32cfc49c4ad2b8943eb752009d677d76a6cdb80335c83d9864ee4c'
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
                      ('header', 'sensor_link', 'non_inside_cache_words')}
    held['holder'] = holder.stable_holder(held['holder'])
    eligible = value['eligible']
    selected = [row for row in eligible['selected'] if row['identifier'] == 0xe40065e2 and row['source_handle'] == 0x8108e0f8]
    if not eligible['qualified'] or not eligible['native_exhausted'] or not eligible['zero_absent'] or len(selected) != 1:
        raise RuntimeError('complete eligible stream lacks the single source-bound Darkness witness/zero absence')
    marker = selected[0]
    held['independent_effect'] = {name: marker[name] for name in ('object_handle', 'export', 'source_handle', 'source_offset', 'identifier', 'adjustment', 'code', 'toc')}
    held['independent_effect']['definition_sha256'] = marker['definition']['sha256']
    held['effect_query'] = {name: eligible['query'][name] for name in ('handle', 'guid')}
    held['effect_sources'] = eligible['context_after']['independent_darkness_sources']
    held['effect_registration'] = value['effect_registration']
    return held


def state(operation):
    predicates = [dict(Operation=0), dict(Operation=1, Inside=False,
                   Volume=dict(Registry=0x446cbbee, Family=58, Index=7))]
    if operation is not None:
        predicates.append(dict(Operation=operation, Identifier=0xe40065e2))
    return dict(Predicates=predicates)


def execute(session, request, guard, measure, await_native, qualify, record_cleanup):
    qualify(None, False)  # Fresh original Shielded plus complete e400/0 gate.
    captured = request('capture-original', 'capture')
    baseline = copy.deepcopy(captured['baseline'])
    identity = {name: captured[name] for name in IDENTITY}
    if identity['session_id'] != session or identity['catalog'] != 'crotas-end' or identity['current']['Index'] != 0:
        raise RuntimeError('wrong owned Crota admission')
    if baseline['filter'] != state(None) or baseline['has_effect'] or baseline['identifier'] != 0 or baseline['operation'] != 0:
        raise RuntimeError('capture is not the original two-predicate vector')
    expected = state(None)
    known_write, uncertain = False, False

    def check(result):
        if any(result[name] != value for name, value in identity.items()):
            raise RuntimeError('owned admission/current/character changed')
        for name in ('retained', 'effective', 'holder', 'darkness_holder', 'darkness_filter', 'lifetime'):
            if result['before'][name] != baseline[name]:
                raise RuntimeError('complete held player or independent/display source changed')
        if result['before']['filter'] != expected:
            raise RuntimeError('before vector differs from last complete write')

    try:
        guard(None, False)
        uncertain = True
        result = request('setup-fixed-Include-e400', 'setup')
        uncertain, known_write = False, True
        check(result)
        expected = state(0)
        if result['committed'] != expected:
            raise RuntimeError('setup changed more than fixed third Include/e400')
        await_native('setup-fixed-Include-e400', 0, False)
        qualify(0, True)  # Fresh positive control and measured pose AFTER setup.
        for label, operation in [('A-Include-control', 0), ('B-Exclude', 1), ('C-Include-restored', 0)]:
            guard(expected['Predicates'][2]['Operation'], True)
            uncertain = True
            result = request(label, 'publish', operation)
            uncertain, known_write = False, True
            check(result)
            expected = state(operation)
            if result['committed'] != expected:
                raise RuntimeError('completed write changed more than third Operation')
            await_native(label, operation, True)
            measure(label, operation, True)
        return dict(identity=identity, original=state(None), control=state(0),
                    scope='Only appended PlayerEffect Operation0/1/0 with fixed Identifier e400. Originaltwo cleanup is separate; no generic enum, count, other predicate, attachment writer or immunity claim.')
    finally:
        cleanup = dict(required=known_write or uncertain, publication_uncertain=uncertain, wrote=False)
        try:
            if known_write and not uncertain:
                guard(expected['Predicates'][2]['Operation'] if len(expected['Predicates']) == 3 else None, False)
                uncertain = True
                result = request('cleanup-authored-original', 'restore')
                uncertain = False
                cleanup.update(wrote=True, result=result)
                check(result)
                if result['committed'] != state(None):
                    raise RuntimeError('originaltwo vector not restored')
                expected = state(None)
                await_native('cleanup-originaltwo', None, False)
                cleanup['native_original_ready'] = True
                measure('Z-authored-originaltwo', None, False)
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
    if not qualification['qualified'] or not qualification['ready'] or not qualification['original']:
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
        item = dict(scope='activity', domain='player_effect_operation', expected_session_id=args.session,
                    catalog='crotas-end', registry=0xF72ADF7F, family=33, sensor_name='of_cleared',
                    baseline_id='EFFECTOP001-' + args.case + '-original', case_id='EFFECTOP001-' + args.case + '-' + label, action=action)
        if inside is not None:
            item.update(field='/Operation', value=inside)
        path = case / (label + '-receipt.json')
        if action in ('setup', 'publish', 'restore'):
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
        process = common.docker(['python3', '/run/evidence/tools/read_crota_effect_operation.py',
                                 '--pid', str(qualification['pid']), '--start-ticks', str(qualification['start_ticks']),
                                 '--guardian', str(qualification['guardian']), '--character', '0x' + qualification['character'],
                                 *(['--original'] if inside is None else ['--operation', str(inside)]), '--output', common.guest(path)])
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
        ready = value['ready']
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

    def qualify(expected_operation, freeze):
        nonlocal measured_pose, held_native
        for attempt in range(6):
            try:
                path, value = measure(f'S-{'measure' if freeze else 'original'}-{attempt:02d}', expected_operation, False)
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
            fresh = guard(expected_operation, False)
            final = fresh['after']['player']
            if held_observation(fresh) != native[0] or any(final[name] != poses[0][name] for name in ('address', 'position', 'angles', 'quaternion')):
                continue
            held_native = held_observation(fresh)
            if freeze:
                measured_pose = copy.deepcopy(final)
            (case / ('measured-baseline.json' if freeze else 'original-qualified-baseline.json')).write_text(json.dumps(fresh, indent=2) + '\n')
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
