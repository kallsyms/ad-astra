#!/usr/bin/env python3
"""Fixed Council006 entry; staged for review, with no serving-code changes."""
import argparse
import importlib.util
import json
import math
from pathlib import Path
import subprocess
import sys
import time


CLIENT = 'd1-visual-semantics-environment-20261026-client'
SERVER = 'd1-visual-semantics-environment-20261026-server'
HOST_ROOT = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/council-normal-motion-006')
CLIENT_ROOT = Path('/run/evidence/council-normal-motion-006')
UUID = 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'
POSITION = [-697.2752685546875, 769.1026611328125, -1134.4736328125]
ANGLES = [1.6035797595977783, -0.0002797290217131376]


def write_new(path, value):
    with path.open('x') as output:
        json.dump(value, output, indent=2)
        output.write('\n')


def load(name, path):
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def checked(argv, output):
    result = subprocess.run(argv, capture_output=True, text=True, timeout=20)
    write_new(output, dict(argv=argv, returncode=result.returncode,
                          stdout=result.stdout, stderr=result.stderr, time=time.time()))
    if result.returncode:
        raise RuntimeError(f'checked command refused; no retry: {output.name}')
    return result


def client_entry():
    sys.path.insert(0, '/run/tools')
    from rpcs3ctl import PineClient
    from rpcs3_assist_probe import process_identity, player_snapshot
    from rpcs3_transition_state import verify_peer

    root = CLIENT_ROOT
    binding = json.loads((root / 'setup/expected-process.json').read_text())
    expected = (binding['pid'], binding['start_ticks'])
    assert time.time() - binding['time'] < 1200
    assert process_identity() == expected
    pine = PineClient(28012)
    verify_peer(28012, expected[0])
    assert pine.query_string('uuid') == UUID
    observer = load('council006_observer', root / 'setup/observer.py')
    tool = [sys.executable, '/run/tools/rpcs3ctl.py']
    write_new(root / 'native/entry-armed.json', dict(time=time.time(), expected=expected))
    checked(tool + ['pad', 'press', 'cross', '--duration', '0.12'],
            root / 'native/launch-cross.json')

    # Loading is read-only. The first qualified Current32/owned-physics sample
    # starts the short in-world budget, before the more expensive barrier join.
    deadline = time.monotonic() + 120
    rejections = []
    with (root / 'native/admission-rejections.jsonl').open('x') as rejected:
        while True:
            assert process_identity() == expected, 'native process lifetime changed'
            try:
                player, owner = player_snapshot(pine)
                assert player['camera']['player_index'] == 0
                assert player['camera']['camera_mode'] == 4
                outer = pine.read('read32', 0x01abc8ac)
                assert 0x10000 <= outer < 0x70000000 - 0x94 and outer % 4 == 0
                assert pine.read('read32', outer + 0x90) == 32
            except (AssertionError, RuntimeError) as error:
                refusal = dict(time=time.time(), type=type(error).__name__,
                               representation=repr(error))
                rejections.append(refusal)
                rejected.write(json.dumps(refusal) + '\n')
                rejected.flush()
                assert time.monotonic() < deadline, 'native Council admission deadline'
                time.sleep(0.25)
            else:
                break
    ready_mono, ready_unix = time.monotonic(), time.time()
    write_new(root / 'native/admission-ready.json', dict(time=ready_unix,
              monotonic=ready_mono, player=player, owner=owner,
              process=expected, loading_rejections=rejections))

    # Reuse the exact readonly source reader, without its pane-position gate.
    # Missing/wrong/pending source now stops, rather than extending setup waits.
    source_reader = load('council006_source_reader', root / 'setup/read_council_shield.py')
    from rpcs3_assist_probe import resolve_component
    from rpcs3_sensor_catalog import catalog
    from rpcs3_interaction_target import read_target
    from rpcs3_vitality_assist import discover_owned_component
    native = source_reader.capture(pine, *expected, owner, catalog(pine)['activity_registry'],
        identity=process_identity, verify_peer=verify_peer, catalog=catalog,
        read_target=read_target, discover=discover_owned_component,
        resolve=resolve_component, player_snapshot=player_snapshot)
    assert native['bound_entity_present'] and native['device_state_stable']
    assert native['resource']['auth_generation'] == native['resource']['enabled'] == 1
    channels = native['observations'][0]['channels']
    assert [(x['current'], x['target'], x['revision_raw'], x['immediate_revision_raw'])
            for x in channels] == [(1, 1, 1, 0), (0, 0, 0, 0), (1, 1, 1, 0)]
    write_new(root / 'native/entry-source.json', native)
    assert time.monotonic() - ready_mono < 10, 'source qualification budget'

    clock = pine.read('read32', 0x01ab6710)
    assert 0x10000 <= clock < 0x70000000 - 16 and clock % 4 == 0
    ticks_before, flip_before = pine.read_many([('read32', clock + 12), ('read64', 0x0189b348)])
    checked(tool + ['pad', 'press', 'r1', '--duration', '0.12'], root / 'native/ordinary-r1.json')
    checked(tool + ['pad', 'stick', 'left', '--x', '0.65', '--y', '0', '--duration', '0.15'],
            root / 'native/ordinary-left.json')
    moved, fresh_owner = player_snapshot(pine, owner)
    assert fresh_owner == owner and math.dist(player['position'], moved['position']) > 0.05
    checked(tool + ['pad', 'stick', 'left', '--x', '-0.65', '--y', '0', '--duration', '0.15'],
            root / 'native/ordinary-return.json')
    time.sleep(0.35)
    fresh, fresh_owner = player_snapshot(pine, owner)
    ticks_after, flip_after = pine.read_many([('read32', clock + 12), ('read64', 0x0189b348)])
    assert fresh_owner == owner and process_identity() == expected
    assert ticks_after > ticks_before and flip_after != flip_before
    write_new(root / 'native/ordinary-liveness.json', dict(time=time.time(), before=player,
              moved=moved, after=fresh, owner=owner, ticks=[ticks_before, ticks_after],
              flips=[flip_before, flip_after], source_clock_pointer=clock))
    assert time.monotonic() - ready_mono < 15, 'setup budget before hop'
    fixed = lambda values: [format(value, '.9f') for value in values]
    hop = tool + ['memory', 'actor', '--physics-component', 'auto', '--expect']
    hop += fixed(fresh['position']) + ['--position'] + fixed(POSITION)
    hop += ['--expect-angles'] + fixed(fresh['angles']) + ['--angles'] + fixed(ANGLES)
    hop += ['--output', str(root / 'native/pane-hop.json')]
    checked(hop, root / 'native/pane-hop-command.json')
    applied = json.loads((root / 'native/pane-hop.json').read_text())
    assert applied['status'] == 'applied' and applied['write_call_returned'] is True
    life = applied['verification_lifetime']
    assert tuple(life['process']) == expected and life['uuid'] == UUID and life['owner'] == owner
    observer.run('qualify')
    elapsed = time.monotonic() - ready_mono
    assert elapsed < 20, 'setup budget before sampler'
    write_new(root / 'native/entry-sampler-start.json', dict(time=time.time(),
              readiness_to_sampler_seconds=elapsed, process=expected, owner=owner))
    observer.run('run')


def host_entry():
    root = HOST_ROOT
    assert not (root / 'native/entry-armed.json').exists()
    # The operator separately qualifies the actual final Launch hover and all
    # immutable preflight receipts before invoking this one-shot command.
    assert json.loads((root / 'setup/final-preflight.json').read_text())['passed'] is True
    launch = ['docker', 'exec', '-e', 'DISPLAY=:99', '-e', 'XDG_CONFIG_HOME=/run/client',
              '-e', 'RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log', CLIENT,
              'python3', str(CLIENT_ROOT / 'setup/entry.py'), 'client']
    with (root / 'native/entry.log').open('x') as log:
        entry = subprocess.Popen(launch, stdout=log, stderr=subprocess.STDOUT)
        controller = None
        try:
            while not (root / 'native/entry-sampler-start.json').exists():
                assert entry.poll() is None, 'entry refused before sampler; no requests'
                time.sleep(0.02)
            with (root / 'server/controller.log').open('x') as control_log:
                controller = subprocess.Popen(['python3', str(root / 'setup/controls.py')],
                    stdout=control_log, stderr=subprocess.STDOUT)
                controller_rc = controller.wait(timeout=20)
            entry_rc = entry.wait(timeout=20)
            write_new(root / 'block-execution.json', dict(time=time.time(), launch_argv=launch,
                      entry_returncode=entry_rc, controller_returncode=controller_rc))
            assert entry_rc == controller_rc == 0, 'bounded block refused; no retry'
        finally:
            for process in (controller, entry):
                if process is not None and process.poll() is None:
                    process.terminate()
                    process.wait(timeout=10)
            # End only this owned lifetime even if a publication was uncertain.
            # No compensating field write or second attempt follows a failure.
            failures = []
            teardown = [(['docker', 'exec', '-e', 'XDG_CONFIG_HOME=/run/client', CLIENT,
                         'python3', '/run/tools/rpcs3ctl.py', 'stop'], root / 'client/stop-command.json'),
                        (['docker', 'stop', SERVER], root / 'server/stop-command.json')]
            for argv, output in teardown:
                try:
                    checked(argv, output)
                except Exception as error:
                    failures.append(repr(error))
            if failures:
                raise RuntimeError('owned teardown requires review: ' + '; '.join(failures))


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('mode', choices=('host', 'client'))
    mode = parser.parse_args().mode
    if mode == 'client':
        client_entry()
    else:
        host_entry()
