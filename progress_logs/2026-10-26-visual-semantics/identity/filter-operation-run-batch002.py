#!/usr/bin/env python3
"""One owned F33 include/remove/reinclude block with separate original restore."""
import argparse
import copy
import hashlib
import json
import os
from pathlib import Path
import subprocess
import time

ROOT = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/identity/trial-001')
OUT = ROOT / 'filter-operation002'
CLIENT = 'd1-visual-semantics-identity-20261026-client'
BINARY = '92bcab5a12b902a5fc1704f9a1025590b1a6515518c8bf015ffef6e61cf677bf'
SOURCE = '/run/filter-operation002/source/'
TOKEN = 0x1C450A3D


def guest(path):
    return '/run/evidence/' + str(path.relative_to(ROOT))


def docker(command):
    return subprocess.run(['docker', 'exec', '-e', 'DISPLAY=:99', '-e', 'XDG_CONFIG_HOME=/run/client',
                           '-e', 'RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log', CLIENT] + command,
                          check=True, capture_output=True, text=True, timeout=20)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--session', required=True)
    args = parser.parse_args()
    console = json.loads((OUT / 'qualified-console.json').read_text())
    player = json.loads((OUT / 'qualified-player.json').read_text())
    original_filter = json.loads((OUT / 'qualified-filter.json').read_text())
    oracle = json.loads((OUT / 'positive-oracle.json').read_text())
    image = ROOT / oracle['image']
    if (not all(v['qualified'] for v in (console, player, original_filter))
            or oracle['prompt'] != 'Deploy Ghost' or oracle['session'] != args.session
            or hashlib.sha256(image.read_bytes()).hexdigest() != oracle['sha256']
            or player['native']['tokens'] != [TOKEN]
            or original_filter['stage'] != 'original'
            or any(console[k] != v[k] for v in (player, original_filter)
                   for k in ('pid', 'start_ticks', 'guardian', 'current'))):
        raise RuntimeError('same-life original native bindings and readable positive oracle required')
    case = OUT / 'case001'
    case.mkdir(exist_ok=False)
    common = dict(scope='activity', domain='player_filter_operation', expected_session_id=args.session,
                  catalog='devils-lair', registry=0x4C63792C, family=33,
                  sensor_name='sp_placement_array._object_filter', baseline_id='F33-ORIGINAL001')
    identity, baseline, held_native = None, None, None
    measured_a_cache = None

    def request(label, action, operation=None):
        nonlocal identity
        item = dict(common, case_id='F33-' + label, action=action,
                    deadline_unix_milli=int((time.time() + 20) * 1000))
        if operation is not None:
            item.update(field='/Operation', value=operation)
        archive = case / (label + '-request.json')
        with archive.open('x') as stream:
            json.dump(item, stream, indent=2); stream.write('\n'); stream.flush(); os.fsync(stream.fileno())
        control = ROOT / 'probe/request.new'
        with control.open('x') as stream:
            json.dump(item, stream); stream.flush(); os.fsync(stream.fileno())
        control.replace(ROOT / 'probe/request.json')
        while time.time() * 1000 < item['deadline_unix_milli'] + 3000:
            receipts = ROOT / 'probe/receipts.jsonl'
            if receipts.exists():
                rows = []
                for line in receipts.read_text().splitlines():
                    try:
                        row = json.loads(line)
                    except json.JSONDecodeError:
                        continue
                    if row.get('case_id') == item['case_id'] and row.get('status') != 'planned':
                        rows.append(row)
                if rows:
                    receipt = rows[-1]
                    (case / (label + '-receipt.json')).write_text(json.dumps(receipt, indent=2) + '\n')
                    if receipt.get('binary_sha256') != BINARY or receipt['status'] not in ('written', 'observed'):
                        raise RuntimeError('refused/uncertain publication: inspect state/wire, no retry')
                    result = receipt['result']
                    actual = {key: result[key] for key in ('session_id', 'catalog', 'activity', 'generation',
                              'occurrence', 'epoch', 'current', 'character_key')}
                    if identity is None:
                        identity = actual
                    if identity != actual or actual['current']['Index'] != 152:
                        raise RuntimeError('actual admission/player/current changed')
                    return result
            time.sleep(.1)
        raise RuntimeError('no terminal receipt: inspect state/wire, no retry')

    def measure(label, stage):
        nonlocal held_native, measured_a_cache
        directory = case / label
        directory.mkdir(exist_ok=False)
        pairs = []
        for boundary in ('before', 'after'):
            console_path, player_path = directory / (boundary + '-console.json'), directory / (boundary + '-player.json')
            shared = ['--pid', str(console['pid']), '--start-ticks', str(console['start_ticks']),
                      '--guardian', str(console['guardian'])]
            docker(['python3', SOURCE + 'read_lair_filter_reference.py'] + shared +
                   ['--binding', guest(OUT / 'qualified-console.json'), '--expected-owner',
                    '0x' + console['target']['entity_handle'], '--component-handle', str(console['component_handle']),
                    '--reference', 'authored', '--required', '1', '--output', guest(console_path)])
            docker(['python3', SOURCE + 'read_lair_player_tokens.py'] + shared +
                   ['--binding', guest(OUT / 'qualified-player.json'), '--character',
                    '0x' + identity['character_key'], '--tokens', json.dumps([TOKEN]), '--output', guest(player_path)])
            filter_path = directory / (boundary + '-filter.json')
            docker(['python3', SOURCE + 'filter-operation-readonly.py'] + shared +
                   ['--character', '0x' + identity['character_key'], '--stage', stage,
                    '--console', guest(console_path), '--player', guest(player_path),
                    '--evidence-root', guest(OUT), '--output', guest(filter_path)])
            c, p, f = [json.loads(path.read_text()) for path in (console_path, player_path, filter_path)]
            if not all(v['qualified'] for v in (c, p, f)):
                raise RuntimeError('native observation refused')
            for value in (c, p):
                for key in ('position', 'angles', 'quaternion'):
                    if value['player'][key] != console['player'][key] or value['player_after'][key] != console['player'][key]:
                        raise RuntimeError('fixed native player/camera pose changed')
            held = dict(console=c['controller'], component=c['component_handle'], reference=c['native_filter'],
                        player=p['native'], candidates=f['native']['player'], selectors=f['native']['selectors'])
            if held_native is None:
                held_native = copy.deepcopy(held)
            elif held != held_native:
                raise RuntimeError('held F4/F12/candidate/selector changed')
            cache = f['native']['filter']['cache_words']
            if label == 'A-include' and boundary == 'before':
                measured_a_cache = cache
            if label == 'A2-include' and cache != measured_a_cache:
                raise RuntimeError('measured scaffold cache did not restore exactly')
            pairs.append(dict(console=c, player=p, filter=f))
            if boundary == 'before':
                docker(['python3', '/run/tools/rpcs3ctl.py', 'screenshot', guest(directory / 'original.png'), '--full-screen'])
        (directory / 'brackets.json').write_text(json.dumps(pairs, indent=2) + '\n')

    try:
        baseline = request('capture-original', 'capture')['baseline']
        measure('Q-original', 'original')
        setup = request('setup-player-include', 'setup')
        if setup['before'] != baseline:
            raise RuntimeError('disclosed setup drifted from captured original')
        time.sleep(.8)
        measure('S-setup-include', 'include')
        for label, operation in [('A-include', 0), ('B-remove', 1), ('A2-include', 0)]:
            result = request(label, 'publish', operation)
            if any(result['before'][k] != baseline[k] for k in ('retained', 'effective', 'console')):
                raise RuntimeError('held full player or console changed')
            time.sleep(.8)
            measure(label, 'include' if operation == 0 else 'exclude')
        restored = request('cleanup-authored-original', 'restore')
        time.sleep(.8)
        measure('Z-authored-original', 'original')
        (case / 'completed.json').write_text(json.dumps(dict(identity=identity, baseline=baseline,
            final=restored['committed'], scope='Await original S05/native/full-image review; no automatic visual acceptance.'), indent=2) + '\n')
    except BaseException as error:
        (case / 'failure.json').write_text(json.dumps(dict(error=repr(error), time=time.time(),
            recovery='No automatic retry or cleanup after uncertain publication; inspect original wire/state first.'), indent=2) + '\n')
        raise


if __name__ == '__main__':
    main()
