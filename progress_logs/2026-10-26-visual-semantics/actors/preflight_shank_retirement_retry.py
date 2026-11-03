#!/usr/bin/env python3
"""Offline original-reader and original-life guard checks, without PINE access."""
import contextlib
import copy
import hashlib
import io
import json
from pathlib import Path
import runpy
import subprocess
import struct
import sys
import tempfile
import types
from unittest.mock import patch

from run_shank_retirement_retry import check_original_life
import run_shank_retirement_retry as runner


HERE = Path(__file__).resolve().parent
READER = HERE / 'retirement-fixed-actor-reader.py'
assert hashlib.sha256(READER.read_bytes()).hexdigest() == 'b8d4c9aa28fbc57cb86281241ee2b33736034714a9f6c69040f8b98ec96ce6d0'
HANDLE, OWNER = 0x17F58007, 0x20FB804E
RESOURCE, SENSOR = 0x607D0000, 0x60AB0000
ACTORS, ENTITIES = 0x60000000, 0x61000000


def read_original(bound, retired, stale=False):
    entry = dict(key='4c63792c', variant=2, index=28, resource_address=RESOURCE,
                 sensor_address=SENSOR, resource_handle=83501327, activity=19,
                 auth_schema='80800868', sense_schema='808005d9',
                 initial_pending=False, update_pending=False)
    memory = {RESOURCE: 0x80CB929B, RESOURCE + 4: 0xA64, RESOURCE + 8: 0x80800904,
              RESOURCE + 0x104: 123, RESOURCE + 0x174: HANDLE if bound else 0xFFFFFFFF,
              RESOURCE + 0x14C: retired, SENSOR: 0x4C63792C, SENSOR + 4: 0x0200001C,
              SENSOR + 8: 0x808005D9, SENSOR + 12: 0x80800868, SENSOR + 0x3C: 19,
              0x01A1E168: ACTORS, 0x01A1E16C: 0x28E0,
              0x01A1D9E8: ENTITIES, 0x01A1D9EC: 0xC0}
    actor = ACTORS + (HANDLE & 8191) * 0x28E0
    for offset, value in zip((0x24, 0x28, 0x2C, 0x30), (RESOURCE, 0, HANDLE + int(stale), OWNER)):
        memory[actor + offset] = value
    entity = ENTITIES + (OWNER & 8191) * 0xC0
    for index in range(48):
        memory[entity + 4 * index] = 0
    memory[entity + 12] = OWNER
    for index, value in enumerate((34.0, -113.0, 5.0), 36):
        memory[entity + 4 * index] = struct.unpack('>I', struct.pack('>f', value))[0]
    accesses = []

    class Pine:
        def __init__(self, port):
            assert port == 28012

        def query_string(self, key):
            assert key == 'uuid'
            return 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'

        def read(self, operation, address):
            assert operation in ('read8', 'read32')
            accesses.append(address)
            return memory[address]

        def read_many(self, requests):
            return [self.read(operation, address) for operation, address in requests]

    ctl = types.ModuleType('rpcs3ctl')
    ctl.PineClient, ctl.read_pid = Pine, lambda: 1234
    transition = types.ModuleType('rpcs3_transition_state')
    transition.verify_peer = lambda port, pid: (port == 28012 and pid == 1234) or (_ for _ in ()).throw(AssertionError())
    catalog = types.ModuleType('rpcs3_sensor_catalog')
    catalog.catalog = lambda client: dict(sensors=[entry])
    with tempfile.TemporaryDirectory() as temporary:
        output = Path(temporary) / 'observation.json'
        argv = ['reader', '--registry', '4c63792c', '--index', '28', '--output', str(output)]
        with patch.dict(sys.modules, rpcs3ctl=ctl, rpcs3_transition_state=transition, rpcs3_sensor_catalog=catalog), \
                patch.object(sys, 'argv', argv), contextlib.redirect_stdout(io.StringIO()):
            result = runpy.run_path(str(READER), run_name='__main__')['result']
        assert json.loads(output.read_text()) == result
    if not bound:
        assert 0x01A1E168 not in accesses and 0x01A1D9E8 not in accesses
    result['native_generation'] = 1  # Independent enclosing wrapper's guarded scalar.
    return result


bound = read_original(True, 0)
unbound = read_original(False, 1)
unbound_zero = read_original(False, 0)
retired_bound = read_original(True, 1)
life = dict(pid=1234, starttime=99, guardian=5678, current=152)
context = dict(life, binding=bound)


def batch(binding):
    return dict(context_before=life, context_after=life, bindings={'28': binding})


assert check_original_life(context, batch(bound))['association'] == 'same-bound-allocation'
assert check_original_life(context, batch(unbound))['association'] == 'controller-explicitly-unbound'
assert check_original_life(context, batch(unbound_zero))['retired_latch'] == 0
assert check_original_life(context, batch(retired_bound))['death_inferred'] is False
rejected = []
for key, value in [('bound_actor_handle', '18f58007'), ('entity_owner', '21fb804e'), ('native_generation', 2)]:
    changed = copy.deepcopy(bound)
    changed[key] = value
    try:
        check_original_life(context, batch(changed))
    except RuntimeError:
        rejected.append(key)
    else:
        raise AssertionError('replacement must stop attribution: ' + key)
try:
    read_original(True, 0, stale=True)
except RuntimeError as error:
    assert str(error) == 'stale actor allocation'
    rejected.append('stale allocation in original reader')
else:
    raise AssertionError('original reader must reject stale allocation')
def exercise_host_window(failure=None):
    with tempfile.TemporaryDirectory() as temporary:
        root = Path(temporary)
        out = root / 'probe/b8-shank-retirement002'
        out.mkdir(parents=True)
        states = {'4c63792c:2:28': runner.INITIAL_ACTOR}
        live_context = dict(context, session='activity-offline-only', held_authority=states)
        live_context['admission'] = dict(session_id=live_context['session'], activity='devils-lair-offline',
            generation=1, occurrence=2, epoch=0, current=dict(Ordinal=152, Hash=998176502, Index=152, Kind=0, Mode=0),
            character_key='200000000ef35ec8', catalog='devils-lair')
        (out / 'context.json').write_text(json.dumps(live_context))
        counters = dict(observations=0, shots=0, inspections=0)

        class Video:
            def __init__(self, command, **kwargs):
                assert 'ffmpeg' in command and command[-1].endswith('/original-lifecycle.mp4')

            def wait(self, timeout):
                assert timeout <= 90
                return 0

        def command_stub(command, **kwargs):
            if command[:2] == ['python3', str(root / 'tools/probe_request.py')]:
                item = json.loads(kwargs['input'])
                assert item['action'] == 'inspect'  # No publication in the damage window.
                counters['inspections'] += 1
                result = copy.deepcopy(live_context['admission'])
                result['states'] = copy.deepcopy(states)
                if failure == 'policy':
                    result['states']['4c63792c:2:28']['Enabled'] = False
                if failure == 'admission':
                    result['occurrence'] = 3
                return subprocess.CompletedProcess(command, 0,
                    stdout=json.dumps(dict(status='observed', binary_sha256=runner.BINARY, result=result)), stderr='')
            assert '--remaining' not in command
            if '/run/evidence/tools/read_shank_generations.py' in command:
                counters['observations'] += 1
                binding = copy.deepcopy(bound if counters['observations'] == 1 else unbound)
                if failure == 'replacement' and counters['observations'] == 2:
                    binding = copy.deepcopy(bound)
                    binding['bound_actor_handle'] = '18f58007'
                (out / Path(command[-1]).name).write_text(json.dumps(batch(binding)))
            elif '/run/tools/rpcs3_enemy_vitality.py' in command:
                value = 0 if failure == 'body-zero' else 0x3F800000
                json.dump(dict(contract={'body': 0}, observation={'words': [value]}), kwargs['stdout'])
            elif str(root / 'tools/aim_local_docker.py') in command:
                assert command[command.index('--fire-seconds') + 1] == '1.5'
                assert command[command.index('--owner') + 1] == str(OWNER)
                counters['shots'] += 1
            elif '/run/tools/rpcs3_weapon_ammo.py' in command:
                json.dump(dict(clip=25 - counters['shots']), kwargs['stdout'])
            else:
                assert 'screenshot' in command
            return subprocess.CompletedProcess(command, 0)

        with patch.object(runner, 'ROOT', root), patch.object(runner, 'OUT', out), \
                patch.object(runner.subprocess, 'run', command_stub), \
                patch.object(runner.subprocess, 'Popen', Video), \
                patch.object(runner.time, 'sleep'), patch.object(sys, 'argv', ['runner', 'window']):
            try:
                runner.main()
            except RuntimeError:
                assert failure in ('policy', 'body-zero', 'admission')
                assert not (out / 'original-window-frozen.json').exists()
            else:
                assert failure in (None, 'replacement')
                frozen = json.loads((out / 'original-window-frozen.json').read_text())
                assert frozen['new_life_requested'] is False
                assert frozen['death_inferred_from_latch'] is False
        if failure in ('policy', 'admission'):
            assert counters['shots'] == counters['observations'] == 0
        elif failure == 'body-zero':
            assert counters['shots'] == 0 and counters['observations'] == 1
        else:
            assert counters['shots'] == 1
        return dict(case=failure or 'one-burst-then-explicit-unbinding', passed=True, **counters)


host = [exercise_host_window(case) for case in (None, 'body-zero', 'policy', 'replacement', 'admission')]
print(json.dumps(dict(native_access=False, counter_or_pool_writes=False,
    original_reader_bound=True, original_reader_explicit_unbound=True,
    unbound_path_did_not_read_actor_or_entity_tables=True,
    retired_not_automatically_death=True, rejected=rejected,
    reader_sha256=hashlib.sha256(READER.read_bytes()).hexdigest(), host_window=host), indent=2))
