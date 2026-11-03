#!/usr/bin/env python3
"""One-off adapter flow check. All PINE, controls and PNG bytes are synthetic."""
from pathlib import Path
import copy
import hashlib
import importlib.util
import json
import struct
import subprocess
import sys
import time
import types
from unittest.mock import patch

OUT = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/trial-001/server/P12-offline-002')
OUT.mkdir()
SCRIPT = Path('/tmp/d1-visual-semantics-20261026/presentation-p12-002/p12_readonly_observe_v2.py')
state = dict(actions=0, action_time=None, mapping_valid=True, owner_valid=True, memory_writes=0)
identity = (99999, 12345)
initial = dict(pid=identity[0], uuid='PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a',
               owner=0x12345678, component=0x60300000, resource_handle=44,
               actor=dict(address=0x60200090, camera=dict(player_index=0, camera_mode=4)),
               limits=[82.5, 82.5, 85.0, 85.0])


def damage():
    if state['action_time'] is None:
        return 0.0
    elapsed = time.monotonic() - state['action_time']
    return .6 if elapsed < 5 else max(0.0, .6 - (elapsed - 5) * .3)


class FakePine:
    def __init__(self, port):
        assert port == 28012

    def read(self, kind, address):
        if address == 0x01B294F0:
            return 0x30010000 if state['mapping_valid'] else 0
        if address == 0x6020004C:
            raise AssertionError('actor row is not the native player row')
        if address == 0x300100CC:
            return 0xEC700000
        if address == 0x30020008:
            return initial['owner']
        if address == 0x300100D4:
            assert kind == 'read8'
            return 1
        raise AssertionError(('unexpected read', kind, hex(address)))

    def read_many(self, commands):
        addresses = [address for kind, address in commands]
        if addresses == [0x01A1D714, 0x01A1D728, 0x01A1D72C]:
            return [0x30020000, 0x60400000, 0x1B0]
        if addresses == [0x30020008 + index * 4 for index in range(20)]:
            return [initial['owner']] + [0xFFFFFFFF] * 19
        if addresses == [0x60400004, 0x60400008, 0x60400018, 0x6040004C]:
            return [0, 0x1122334455667788, 0x2000000021F35EC8, 0xEC700000]
        if addresses == [0x60300000 + offset for offset in (0, 8, 0x1C, 0x4D0, 0x4D4)]:
            return [0x80A6A11F, 0x80AABD40, initial['owner'], 4, 0x80802C31]
        assert addresses == [0x60300000 + offset for offset in (0x4E0, 0x4EC, 0x508, 0x514)]
        return [struct.unpack('>I', struct.pack('>f', value))[0] for value in (damage(), damage(), 0, 0)]

    def write(self, *args):
        state['memory_writes'] += 1
        raise AssertionError('memory write prohibited')

    write_many = write


class FakeProbe:
    def __init__(self, *args):
        pass

    def read(self):
        if not state['owner_valid']:
            raise RuntimeError('synthetic owner changed')
        return copy.deepcopy(initial)

    def guard(self, previous):
        return self.read()


def fake_cache(client):
    return dict(health=85.0, maximum_health=85.0, shield=82.5 * (1 - damage()),
                maximum_shield=82.5, camera_mode=4, player_index=0)


sys.modules['rpcs3ctl'] = types.SimpleNamespace(PineClient=FakePine)
sys.modules['rpcs3_vitals'] = types.SimpleNamespace(snapshot=fake_cache, VITALS=0x01AB6B30)
sys.modules['rpcs3_vitality_assist'] = types.SimpleNamespace(
    inspect=lambda client: copy.deepcopy(initial), DEFINITION=0x80A6A11F,
    SCHEMA=0x80AABD40, OFFSETS=(0x20, 0x24, 0x98, 0x9C),
    BASELINES=((82.5, 82.5, 85.0, 85.0),))
sys.modules['rpcs3_assist_probe'] = types.SimpleNamespace(
    OwnedComponentProbe=FakeProbe, process_identity=lambda: identity)
spec = importlib.util.spec_from_file_location('p12_adapter', SCRIPT)
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)


def invoke(arguments):
    with patch.object(sys, 'argv', [str(SCRIPT), *arguments]):
        module.main()


def fake_run(command, **kwargs):
    assert command[:2] == ['python3', '/run/tools/rpcs3ctl.py']
    if command[2] == 'screenshot':
        Path(command[3]).write_bytes(b'OFFLINE_ONLY_NOT_A_NATIVE_PNG')
    else:
        assert command[2:] == ['pad', 'press', 'l2', '--duration', '0.12']
        state['actions'] += 1
        assert state['actions'] == 1
        state['action_time'] = time.monotonic()
    return subprocess.CompletedProcess(command, 0, '', '')


qualification = OUT / 'qualification'
invoke(['qualify', '--output-dir', str(qualification)])
proof_original = OUT / 'OFFLINE_UI.txt'
proof_original.write_text('OFFLINE_ONLY_SYNTHETIC_QUALIFICATION')
proof = OUT / 'ui-proof.json'
proof.write_text(json.dumps(dict(native_equipped_grenade='Flashbang',
                                 native_input_binding='L2: Grenade', native_grenade_ready=True,
                                 process=list(identity), originals=[dict(path=str(proof_original),
                                 sha256=hashlib.sha256(proof_original.read_bytes()).hexdigest())])))
with patch.object(subprocess, 'run', fake_run):
    invoke(['observe', '--output-dir', str(OUT / 'episode'), '--native-qualification',
            str(qualification / 'initial.json'), '--ui-proof', str(proof)])
outcome = json.loads((OUT / 'episode/outcome.json').read_text())
samples = [json.loads(line) for line in (OUT / 'episode/native-samples.jsonl').read_text().splitlines()]
assert outcome['status'] == 'recorded_pending_native_and_original_visual_review', outcome
assert state['actions'] == 1 and state['memory_writes'] == 0
assert len(outcome['original_frames']) == 6 and len(samples) >= 80
assert min(row['cache']['shield'] for row in samples) < 82.5
assert samples[-1]['cache']['shield'] == 82.5
assert outcome['reader_stopped'] and not outcome['reader_errors']
state['mapping_valid'] = False
try:
    invoke(['qualify', '--output-dir', str(OUT / 'bad-mapping')])
    raise AssertionError('bad mapping accepted')
except RuntimeError as error:
    assert 'mapping' in str(error)
assert state['actions'] == 1 and state['memory_writes'] == 0
state['mapping_valid'] = True
state['owner_valid'] = False
try:
    invoke(['qualify', '--output-dir', str(OUT / 'bad-owner')])
    raise AssertionError('bad owner accepted')
except RuntimeError as error:
    assert 'owner changed' in str(error)
receipt = dict(status='passed', synthetic_offline_only=True, real_runtime_launches=0,
               real_memory_reads=0, memory_writes=state['memory_writes'], actions_stubbed=state['actions'],
               samples=len(samples), frames_stubbed=len(outcome['original_frames']),
               adapter_sha256=hashlib.sha256(SCRIPT.read_bytes()).hexdigest(),
               branches=['full baseline/action/regen flow', 'cache mapping refusal', 'owner refusal', 'actor/player row namespace distinction'],
               outcome=outcome)
(OUT / 'receipt.json').write_text(json.dumps(receipt, indent=2) + '\n')
print(json.dumps({key: value for key, value in receipt.items() if key != 'outcome'}))
