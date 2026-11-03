#!/usr/bin/env python3
"""One fixed holder Targets contrast, with separately journaled null-Filter setup."""
import argparse
import copy
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import time
import traceback

import read_crota_holder_targets as holder
import read_crota_volume_source as volume

HOST = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/holder-targets001/runtime001')
ROOT = HOST / 'evidence'
CLIENT = 'd1-visual-semantics-equipment-holder-targets001-client'
SERVER = 'd1-visual-semantics-equipment-holder-targets001-server'
BINARY = '54b82bcc96c2c15bb49d973f6b0079b9e9df86caf132824ef95ae8159177a2ae'
IDENTITY = ('session_id', 'catalog', 'activity', 'generation', 'occurrence', 'epoch', 'current', 'character_key')
REFERENCE = dict(Registry=0xf72adf7f, Family=33, Index=94)
NULL = dict(Registry=0x811c9dc5, Family=-1, Index=-1)
AUTHORED = dict(Unknown00=False, Unknown04=0, Filter=REFERENCE, Targets=None)
ABSENT = dict(Unknown00=False, Unknown04=0, Filter=NULL, Targets=None)
ACTIVE = dict(Unknown00=False, Unknown04=0, Filter=NULL, Targets={})


def docker(command):
    return subprocess.run(['docker', 'exec', '-e', 'DISPLAY=:99', '-e', 'XDG_CONFIG_HOME=/run/client',
                           '-e', 'RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log', '-e',
                           'PYTHONPATH=/run/evidence/tools:/run/tools', CLIENT] + command,
                          capture_output=True, text=True, timeout=25)


def guest(path):
    return '/run/evidence/' + str(path.relative_to(ROOT))


def held_observation(value):
    held = copy.deepcopy(value['after'])
    for name in ('player', 'camera', 'filter', 'other_authority_pending'):
        held.pop(name, None)
    held['volume'] = volume.stable_observation(held['volume'])
    held['filter'] = {name: value['after']['filter'][name] for name in ('header', 'sensor_link', 'cache_words')}
    held['holder'] = holder.stable_holder(held['holder'])
    return held


def execute(request, guard, await_native, measure, positive, cleanup_record):
    """Uncertain whole-write outcomes stop every dependent publication."""
    identity = None
    original = request('filter', 'capture-original', 'capture')
    baseline = original['baseline']
    if baseline['holder'] != AUTHORED:
        raise RuntimeError('authored source holder differs before setup')
    identity = {name: original[name] for name in IDENTITY}
    filter_written = targets_written = uncertain = targets_captured = False
    expected = copy.deepcopy(AUTHORED)

    def verify(result, wanted):
        if any(result[name] != identity[name] for name in IDENTITY):
            raise RuntimeError('admitted owner/lifetime/current changed')
        if any(result['before'][name] != baseline[name]
               for name in ('retained', 'effective', 'filter', 'lifetime')):
            raise RuntimeError('held player/F33/lifetime drifted')
        if result['committed'] != wanted:
            raise RuntimeError('actual committed holder differs from exact typed state')

    try:
        guard('authored', False)
        uncertain = True
        result = request('filter', 'setup-null-filter', 'publish', NULL)
        uncertain = False
        filter_written = True
        verify(result, ABSENT)
        expected = copy.deepcopy(ABSENT)
        await_native('setup-null-filter', 'absent', False)
        captured = request('targets', 'capture-null-absent', 'capture')
        if any(captured[name] != identity[name] for name in IDENTITY):
            raise RuntimeError('target baseline admission differs')
        snap = captured['baseline']
        if snap['holder_without_targets'] != ABSENT or snap['targets_mode'] != 'absent':
            raise RuntimeError('target capture is not null/absent setup')
        if any(snap[name] != baseline[name] for name in ('retained', 'effective', 'filter', 'lifetime')):
            raise RuntimeError('null setup changed held baseline')
        targets_captured = True
        for label, mode, wanted in [('A-all-players', 'all_players', ACTIVE),
                                    ('B-absent', 'absent', ABSENT),
                                    ('A2-all-players', 'all_players', ACTIVE)]:
            prior = 'all_players' if expected['Targets'] is not None else 'absent'
            guard(prior, label != 'A-all-players')
            uncertain = True
            result = request('targets', label, 'publish', mode)
            uncertain = False
            targets_written = True
            verify(result, wanted)
            expected = copy.deepcopy(wanted)
            await_native(label, mode, label != 'A-all-players')
            image, value = measure(label, mode, label != 'A-all-players')
            if label == 'A-all-players':
                positive(image, value)
        return dict(identity=identity, scope='Sole Targets union under held null Filter; UI Shielded only.')
    finally:
        cleanup = dict(required=filter_written or targets_written or uncertain,
                       publication_uncertain=uncertain, targets_restored=False, filter_restored=False)
        try:
            if not uncertain and targets_captured:
                prior = 'all_players' if expected['Targets'] is not None else 'absent'
                guard(prior, False)
                uncertain = True
                result = request('targets', 'cleanup-targets-absent', 'restore')
                uncertain = False
                verify(result, ABSENT)
                expected = copy.deepcopy(ABSENT)
                await_native('cleanup-targets-absent', 'absent', False)
                cleanup['targets_restored'] = True
            if not uncertain and filter_written and expected == ABSENT:
                guard('absent', False)
                uncertain = True
                result = request('filter', 'cleanup-authored-filter', 'restore')
                uncertain = False
                verify(result, AUTHORED)
                await_native('cleanup-authored-filter', 'authored', False)
                measure('Z-authored-restored', 'authored', False)
                cleanup['filter_restored'] = True
        except BaseException as error:
            cleanup['error'] = repr(error)
            raise
        finally:
            cleanup['publication_uncertain'] = uncertain
            cleanup_record(cleanup)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--session', required=True)
    parser.add_argument('--qualification', type=Path, required=True)
    args = parser.parse_args()
    qualification = json.loads(args.qualification.read_text())
    if not qualification['qualified'] or not qualification['ready'] or qualification['expected_targets'] != 'authored':
        raise RuntimeError('fresh exact authored native source/owned qualification required')
    case = ROOT / 'case001/measured001'
    case.mkdir(exist_ok=False)
    index = 0
    pose = held_native = None

    def request(domain, label, action, value=None):
        item = dict(scope='activity', domain='holder_' + domain, action=action,
                    expected_session_id=args.session, catalog='crotas-end', registry=0xf72adf7f,
                    family=24, sensor_name='ho_invulnerable', baseline_id='TARGETS001-' + domain,
                    case_id='TARGETS001-' + label)
        if value is not None:
            item.update(field='/Filter' if domain == 'filter' else '/Targets', value=value)
        path = case / (label + '-receipt.json')
        with path.open('x') as output:
            process = subprocess.run([sys.executable, str(ROOT / 'tools/probe_request.py')],
                                     input=json.dumps(item), text=True, stdout=output,
                                     stderr=subprocess.PIPE, timeout=28)
        if process.returncode:
            raise RuntimeError('refused/uncertain publication; no retry: ' + process.stderr)
        receipt = json.loads(path.read_text())
        if receipt['binary_sha256'] != BINARY or receipt['status'] not in ('written', 'observed'):
            raise RuntimeError('wrong binary or unsuccessful terminal receipt')
        return receipt['result']

    def observe(label, mode, measured):
        nonlocal index
        directory = case / f'native-{index:03d}-{label}'
        index += 1
        directory.mkdir()
        path = directory / 'observation.json'
        result = docker(['python3', '/run/evidence/tools/read_crota_holder_targets.py',
                         '--pid', str(qualification['pid']), '--start-ticks', str(qualification['start_ticks']),
                         '--guardian', str(qualification['guardian']), '--character', '0x' + qualification['character'],
                         '--targets', mode, '--output', guest(path)])
        value = json.loads(path.read_text())
        if result.returncode or not value['qualified']:
            raise RuntimeError('native source/owner refusal: ' + str(value.get('refusal')))
        if held_native is not None and held_observation(value) != held_native:
            raise RuntimeError('held source/player/F33/native fields changed')
        if measured:
            for observation in value['observations']:
                if any(observation['player'][name] != pose[name]
                       for name in ('address', 'position', 'angles', 'quaternion')):
                    raise RuntimeError('measured owned pose changed')
        return value

    def guard(mode, measured):
        value = observe('guard', mode, measured)
        if not value['ready']:
            raise RuntimeError('prepublication native application is not coherent/ready')
        return value

    def await_native(label, mode, measured):
        deadline = time.monotonic() + 8
        while True:
            value = observe('await-' + label, mode, measured)
            if value['ready']:
                return value
            if time.monotonic() >= deadline:
                raise RuntimeError('known write did not reach native application; no resend')
            time.sleep(.15)

    def measure(label, mode, measured):
        folder = case / label
        folder.mkdir()
        last_path = last_value = None
        for suffix, delay in [('00', .3), ('01', 1.2)]:
            time.sleep(delay)
            before = guard(mode, measured)
            path = folder / ('original-' + suffix + '.png')
            result = docker(['python3', '/run/tools/rpcs3ctl.py', 'screenshot', guest(path), '--full-screen'])
            if result.returncode:
                raise RuntimeError('original screenshot failed: ' + result.stderr)
            after = guard(mode, measured)
            (folder / ('brackets-' + suffix + '.json')).write_text(json.dumps([before, after], indent=2) + '\n')
            last_path, last_value = path, after
        return last_path, last_value

    def positive(image, value):
        nonlocal pose, held_native
        observations = value['observations']
        if any(observation['player'][name] != observations[0]['player'][name]
               for observation in observations for name in ('address', 'position', 'angles', 'quaternion')):
            raise RuntimeError('positive A pose is unsettled')
        print(json.dumps(dict(stage='review-positive-A-Shielded', image=str(image),
                              sha256=hashlib.sha256(image.read_bytes()).hexdigest())), flush=True)
        if input().strip() != 'positive':
            raise RuntimeError('positive A Shielded not confirmed; B remains unrun')
        fresh = guard('all_players', False)
        if held_observation(fresh) != held_observation(value):
            raise RuntimeError('positive A source drifted before measured baseline')
        final = fresh['after']['player']
        if any(final[name] != observations[0]['player'][name]
               for name in ('address', 'position', 'angles', 'quaternion')):
            raise RuntimeError('positive A pose drifted before B')
        pose, held_native = copy.deepcopy(final), held_observation(fresh)
        (case / 'measured-baseline.json').write_text(json.dumps(fresh, indent=2) + '\n')

    status = dict(status='failed', session=args.session)
    try:
        result = execute(request, guard, await_native, measure, positive,
                         lambda item: (case / 'authority-cleanup.json').write_text(json.dumps(item, indent=2) + '\n'))
        status.update(status='completed', result=result)
    except BaseException as error:
        status.update(error=repr(error), traceback=traceback.format_exc())
        raise
    finally:
        commands = [
            ['docker', 'exec', '-e', 'DISPLAY=:99', '-e', 'XDG_CONFIG_HOME=/run/client',
             '-e', 'RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log', CLIENT,
             'python3', '/run/tools/rpcs3ctl.py', 'stop'],
            ['docker', 'stop', SERVER],
            [sys.executable, str(ROOT / 'tools/record_local_docker.py'), 'finish', '--metadata',
             str(ROOT / 'case001/recording001.json'), '--output', str(ROOT / 'client/holder-targets001-original.mp4')],
            ['docker', 'stop', CLIENT]]
        status['teardown'] = []
        for command in commands:
            result = subprocess.run(command, capture_output=True, text=True)
            status['teardown'].append(dict(command=command, code=result.returncode,
                                            stdout=result.stdout, stderr=result.stderr))
        status['closed_at'] = time.time()
        (case / 'closure.json').write_text(json.dumps(status, indent=2) + '\n')
        print(json.dumps(dict(status=status['status'], teardown_codes=[r['code'] for r in status['teardown']])), flush=True)


if __name__ == '__main__':
    main()
