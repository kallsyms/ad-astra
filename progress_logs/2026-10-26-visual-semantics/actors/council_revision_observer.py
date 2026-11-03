#!/usr/bin/env python3
"""Trial-local Council observer; uses the existing guarded read-only reader."""
import argparse
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import subprocess
import sys
import time


ROOT = Path('/run/evidence/probe/f4-council-revision001')


def check_observation(context, player, native, revision, target):
    """Compare applied physical state, independently of received authority."""
    baseline = context['native']
    if (not native['bound_entity_present'] or native['guardian'] != context['guardian']
            or native['target'] != baseline['target']
            or native['device_handle'] != baseline['device_handle']
            or native['sensor'] != baseline['sensor']
            or native['resource']['auth_generation'] != 1
            or native['resource']['enabled'] != 1):
        raise RuntimeError('bound source/owner/controller changed')
    for key in ('position', 'angles', 'quaternion'):
        if player[key] != context['player'][key]:
            raise RuntimeError('player/camera pose changed: ' + key)
    for sample in native['observations']:
        if sample['channels'][:2] != baseline['observations'][0]['channels'][:2]:
            raise RuntimeError('held channel 0/1 changed')
        channel = sample['channels'][2]
        if (channel['revision_raw'] != revision or channel['immediate_revision_raw'] != 0
                or channel['target'] != target or abs(channel['current'] - target) > 1e-5):
            raise RuntimeError('applied physical channel 2 differs from phase expectation')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('mode', choices=('qualify', 'measure'))
    parser.add_argument('--session')
    parser.add_argument('--phase')
    parser.add_argument('--revision', type=int)
    parser.add_argument('--target', type=int, choices=(0, 1))
    args = parser.parse_args()
    os.environ.setdefault('RPCS3_RUNTIME_LOG', '/run/client/rpcs3/RPCS3.log')
    sys.path.insert(0, '/run/tools')
    from rpcs3_assist_probe import player_snapshot, process_identity, resolve_component
    from rpcs3_interaction_target import read_target
    from rpcs3_sensor_catalog import catalog
    from rpcs3_transition_state import verify_peer
    from rpcs3_vitality_assist import discover_owned_component
    from rpcs3ctl import PineClient
    spec = importlib.util.spec_from_file_location('shield_reader', '/run/evidence/tools/read_council_shield.py')
    reader = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(reader)
    client = PineClient(28012)
    if args.mode == 'qualify':
        if not args.session or not args.session.startswith('activity-'):
            parser.error('fresh actual session required')
        identity = process_identity()
        player, guardian = player_snapshot(client)
        context = dict(pid=identity[0], start_ticks=identity[1], guardian=guardian,
                       registry=catalog(client)['activity_registry'], session=args.session)
    else:
        if args.phase not in ('A-baseline', 'B-equal-hide', 'C-newer-hide', 'D-equal-show', 'E-newer-show'):
            parser.error('exact planned phase required')
        context = json.loads((ROOT / 'context.json').read_text())

    def observe():
        player, guardian = player_snapshot(client, context['guardian'])
        native = reader.capture(client, context['pid'], context['start_ticks'], guardian,
            context['registry'], identity=process_identity, verify_peer=verify_peer,
            catalog=catalog, read_target=read_target, discover=discover_owned_component,
            resolve=resolve_component, player_snapshot=player_snapshot)
        return dict(time=time.time(), player=player, native=native)

    if args.mode == 'qualify':
        first = observe()
        context.update(player=first['player'], native=first['native'])
        check_observation(context, first['player'], first['native'], 1, 1)
        second = observe()
        check_observation(context, second['player'], second['native'], 1, 1)
        context['qualification_second'] = second
        with (ROOT / 'context.json').open('x') as output:
            json.dump(context, output, indent=2)
            output.write('\n')
        print(json.dumps(context))
        return

    destination = ROOT / args.phase
    destination.mkdir(exist_ok=False)
    samples = []
    for index in range(4):
        before = observe()
        image = destination / f'{index:02d}.png'
        subprocess.run([sys.executable, '/run/tools/rpcs3ctl.py', 'screenshot', str(image),
                        '--full-screen'], check=True, stdout=subprocess.DEVNULL)
        after = observe()
        samples.append(dict(image=image.name, sha256=hashlib.sha256(image.read_bytes()).hexdigest(),
                            before=before, after=after))
        with (destination / 'samples.json').open('w') as output:
            json.dump(samples, output, indent=2)
            output.write('\n')
        for bracket in (before, after):
            check_observation(context, bracket['player'], bracket['native'], args.revision, args.target)
        print(json.dumps(dict(phase=args.phase, frame=index, sha256=samples[-1]['sha256'])), flush=True)
        time.sleep(.4)


if __name__ == '__main__':
    main()
