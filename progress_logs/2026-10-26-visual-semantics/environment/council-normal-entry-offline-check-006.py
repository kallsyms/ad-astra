#!/usr/bin/env python3
"""Rehearse the fixed006 orchestration with original pose fixtures and stubbed IO."""
import copy
import hashlib
import importlib.util
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import time
import types
from unittest import mock


BASE = Path(__file__).resolve().parent
SOURCE = BASE / 'council-normal-entry-006.py'
FIXTURE = BASE / 'council-immediate-readiness-002/readiness.json'


def module():
    spec = importlib.util.spec_from_file_location('entry006', SOURCE)
    value = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(value)
    return value


def folders(root):
    for name in ('setup', 'native', 'client', 'server'):
        (root / name).mkdir()


def client_scenario(label):
    entry = module()
    fixture = json.loads(FIXTURE.read_text())
    original = fixture['player_before']
    assert original['camera']['player_index'] == 0 and original['camera']['camera_mode'] == 4
    expected = tuple(fixture['process'])
    owner = fixture['guardian']
    actions, observed, clock = [], [], [0.0]
    pose = copy.deepcopy(original)
    calls = [0]

    class Pine:
        def query_string(self, key):
            assert key == 'uuid'
            return entry.UUID

        def read(self, kind, address):
            return {0x01abc8ac: 0x60001000, 0x60001090: 32,
                    0x01ab6710: 0x60002000}[address]

        def read_many(self, locations):
            calls[0] += 1
            return [100, 1000] if calls[0] == 1 or label == 'no-tick-progress' else [102, 2000]

    def player_snapshot(pine, expected_owner=None):
        assert expected_owner in (None, owner)
        current = copy.deepcopy(pose)
        if label == 'following-mode0':
            current['camera']['camera_mode'] = 0
        return current, owner

    def capture(*args, **kwargs):
        if label == 'slow-source':
            clock[0] += 11
        channels = [dict(current=c, target=c, revision_raw=r, immediate_revision_raw=0)
                    for c, r in [(1, 1), (0, 0), (1, 1)]]
        return dict(bound_entity_present=True, device_state_stable=True,
                    resource=dict(auth_generation=1, enabled=0 if label == 'wrong-source' else 1),
                    observations=[dict(channels=channels)])

    def observe(mode):
        observed.append(mode)
        if label == 'qualify-refused' and mode == 'qualify':
            raise RuntimeError('stubbed source/view refusal')
        if label == 'sampler-refused' and mode == 'run':
            raise AssertionError()

    with tempfile.TemporaryDirectory() as temporary:
        root = Path(temporary)
        folders(root)
        entry.CLIENT_ROOT = root
        (root / 'setup/expected-process.json').write_text(json.dumps(
            dict(pid=expected[0], start_ticks=expected[1], time=time.time())))

        def run(argv, **kwargs):
            actions.append(argv)
            if 'memory' in argv:
                if label != 'missing-hop-journal':
                    (root / 'native/pane-hop.json').write_text(json.dumps(dict(
                        status='applied', write_call_returned=True,
                        verification_lifetime=dict(process=expected, uuid=entry.UUID, owner=owner))))
                code = 1 if label == 'uncertain-hop' else 0
            else:
                code = 1 if label == 'input-refused' and 'r1' in argv else 0
                if '--x' in argv and argv[argv.index('--x') + 1] == '0.65' and label != 'no-movement':
                    pose['position'][0] += 0.1
            return subprocess.CompletedProcess(argv, code, stdout='offline stub', stderr='')

        stubs = {
            'rpcs3ctl': types.SimpleNamespace(PineClient=lambda _: Pine()),
            'rpcs3_assist_probe': types.SimpleNamespace(process_identity=lambda: expected,
                player_snapshot=player_snapshot, resolve_component=lambda *args: None),
            'rpcs3_transition_state': types.SimpleNamespace(verify_peer=lambda *args: None),
            'rpcs3_sensor_catalog': types.SimpleNamespace(catalog=lambda _: dict(activity_registry=4)),
            'rpcs3_interaction_target': types.SimpleNamespace(read_target=lambda *args: None),
            'rpcs3_vitality_assist': types.SimpleNamespace(discover_owned_component=lambda *args: None),
        }
        loaded = lambda name, path: (types.SimpleNamespace(capture=capture)
            if name.endswith('source_reader') else types.SimpleNamespace(run=observe))
        def monotonic():
            clock[0] += 0.001
            return clock[0]

        failure = None
        with mock.patch.dict(sys.modules, stubs), mock.patch.object(entry, 'load', loaded), \
             mock.patch.object(entry.subprocess, 'run', run), \
             mock.patch.object(entry.time, 'monotonic', monotonic), \
             mock.patch.object(entry.time, 'sleep', lambda seconds: clock.__setitem__(0, clock[0] + seconds)):
            try:
                entry.client_entry()
            except Exception as error:
                failure = dict(type=type(error).__name__, representation=repr(error))
        assert (failure is None) == (label == 'success')
        hops = sum('memory' in argv for argv in actions)
        rejected = (root / 'native/admission-rejections.jsonl').read_text().splitlines()
        if label in ('following-mode0', 'wrong-source', 'slow-source', 'input-refused', 'no-movement', 'no-tick-progress'):
            assert hops == 0 and not observed
        if label == 'following-mode0':
            assert rejected and not (root / 'native/admission-ready.json').exists()
            assert len(actions) == 1  # Launch Cross only; no in-world action.
        if label in ('uncertain-hop', 'missing-hop-journal'):
            assert hops == 1 and not observed
        if label == 'success':
            assert hops == 1 and observed == ['qualify', 'run']
        return dict(case=label, passed=True, failure=failure, action_count=len(actions),
                    hop_attempts=hops, observer_modes=observed, flushed_rejections=len(rejected))


def host_scenario(label):
    entry = module()
    calls, cleanup = [], []
    with tempfile.TemporaryDirectory() as temporary:
        root = Path(temporary)
        folders(root)
        entry.HOST_ROOT = root
        (root / 'setup/final-preflight.json').write_text('{"passed":true}')

        class Process:
            def __init__(self, argv, **kwargs):
                self.argv, self.returncode = argv, None
                calls.append(argv)
                if 'client' in argv:
                    if label == 'entry-refused':
                        self.returncode = 1
                    else:
                        (root / 'native/entry-sampler-start.json').write_text('{}')

            def poll(self):
                return self.returncode

            def wait(self, timeout):
                self.returncode = 1 if label == 'controller-refused' and 'client' not in self.argv else 0
                return self.returncode

            def terminate(self):
                self.returncode = -15

        def stop(argv, output):
            cleanup.append(argv)
            if label == 'client-stop-refused' and 'exec' in argv:
                raise RuntimeError('stubbed stop error')

        failure = None
        with mock.patch.object(entry.subprocess, 'Popen', Process), mock.patch.object(entry, 'checked', stop):
            try:
                entry.host_entry()
            except Exception as error:
                failure = repr(error)
        assert (failure is None) == (label == 'success')
        assert len(cleanup) == 2 and cleanup[-1] == ['docker', 'stop', entry.SERVER]
        assert len(calls) == (1 if label == 'entry-refused' else 2)
        return dict(case=label, passed=True, failure=failure,
                    controller_started=len(calls) == 2, owned_teardown_attempts=len(cleanup))


if __name__ == '__main__':
    clients = [client_scenario(label) for label in ('success', 'following-mode0', 'wrong-source',
        'slow-source', 'input-refused', 'no-movement', 'no-tick-progress', 'uncertain-hop',
        'missing-hop-journal', 'qualify-refused', 'sampler-refused')]
    hosts = [host_scenario(label) for label in ('success', 'entry-refused',
        'controller-refused', 'client-stop-refused')]
    receipt = dict(time=time.time(),scope='offline stubbed IO; no emulator/network/guest access',
        source_sha256=hashlib.sha256(SOURCE.read_bytes()).hexdigest(),
        original_fixture=dict(path=str(FIXTURE),sha256=hashlib.sha256(FIXTURE.read_bytes()).hexdigest(),
                              held_native_camera_mode=4, negative_camera_mode=0),
        client_scenarios=clients,host_scenarios=hosts,passed=True)
    output = BASE / 'council-normal-entry-offline-check-006.json'
    with output.open('x') as file:
        json.dump(receipt,file,indent=2)
        file.write('\n')
    print(json.dumps(receipt,indent=2))
