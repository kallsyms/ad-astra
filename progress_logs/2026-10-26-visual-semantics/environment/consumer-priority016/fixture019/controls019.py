"""Offline complete-caller refusal controls; no network, RPCS3 or field write."""
import copy
import hashlib
import json
from pathlib import Path
import sys
import tempfile
from unittest.mock import patch

import once019 as caller

LIFE = {'Phase': 3, 'PhaseIndex': 2, 'PhaseHash': 0x12e7bbcc, 'MapBubble': 1,
        'SpawnOverrideSlice': 8, 'SpawnPointName': 0xe65d6fee, 'held': [1, 2]}
BASELINE = {'lifetime_key': {'key': 0x4786c0e0, 'variant': 16, 'index': 3},
            'current': {'Index': 8}, 'lifetime': LIFE, 'session_id': 'control',
            'lifetime_sha256': hashlib.sha256(caller.canonical(LIFE)).hexdigest()}
NATIVE = {'process': [99, 123], 'uuid': 'qualified', 'owner': 1234,
          'native_player_datum': 0xec700000, 'character_key_hex': '2000000011f35ec8',
          'hardware_sha256': 'fixed', 'current_slice_raw': 8, 'fallback_raw': 0xe65d6fee,
          'actor': {'position': [1, 2, 3]}, 'data_base': 0x60000000}


def refuse(function):
    try:
        function()
    except (RuntimeError, KeyError):
        return
    raise AssertionError('invalid control unexpectedly passed')


passed = []
caller.validate_baseline(BASELINE)
passed.append('actual typed baseline')
for key, value in (('SpawnPointName', 0x4fbe0667), ('SpawnOverrideSlice', -1), ('PhaseIndex', 3)):
    changed = copy.deepcopy(BASELINE)
    changed['lifetime'][key] = value
    changed['lifetime_sha256'] = hashlib.sha256(caller.canonical(changed['lifetime'])).hexdigest()
    refuse(lambda: caller.validate_baseline(changed))
    passed.append('baseline refuses ' + key)
changed = copy.deepcopy(NATIVE)
changed['actor']['position'] = [50, 60, 70]
changed['data_base'] += 0x1000
caller.same_owned_lifetime(NATIVE, changed)
passed.append('motion/pointer observation allowed')
for key in ('owner', 'native_player_datum', 'current_slice_raw', 'fallback_raw'):
    changed = copy.deepcopy(NATIVE)
    changed[key] += 1
    refuse(lambda: caller.same_owned_lifetime(NATIVE, changed))
    passed.append('native refuses ' + key)

for mode in ('good', 'pre-native-refusal', 'uncertain', 'post-owner-change'):
    with tempfile.TemporaryDirectory() as temporary:
        root = Path(temporary)
        evidence, probe = root / 'evidence', root / 'probe'
        evidence.mkdir()
        probe.mkdir()
        observer = root / 'observer.log'
        observer.write_text('trace SIGUSR1 trigger armed\n')
        calls = []

        def server_file(args, name, optional=False):
            if name == 'baseline.json':
                return json.dumps(BASELINE).encode()
            blob = (probe / 'request.json').read_bytes()
            request = json.loads(blob)
            after = copy.deepcopy(LIFE)
            after['SpawnOverrideSlice'], after['SpawnPointName'] = request['slice'], 0x4fbe0667
            row = {'status': 'written', 'request': request,
                   'request_sha256': hashlib.sha256(blob).hexdigest(),
                   'before': LIFE, 'requested': after, 'committed': after,
                   'whole_write_confirmed': True}
            if mode == 'uncertain':
                row.update(status='publication_error_state_may_be_uncertain',
                           uncertain_result=True, do_not_retry=True)
            return (json.dumps(row) + '\n').encode()

        def native(args, name):
            calls.append(name)
            if mode == 'pre-native-refusal':
                raise RuntimeError('controlled prewrite native refusal')
            value = copy.deepcopy(NATIVE)
            if name.endswith('after') and mode == 'post-owner-change':
                value['owner'] += 1
            return value

        argv = ['once019.py', '--client', 'own-client', '--server', 'own-server',
                '--pid', '99', '--start-ticks', '123', '--slice', '-1',
                '--evidence', str(evidence), '--probe', str(probe), '--observer-log', str(observer)]
        with patch.object(sys, 'argv', argv), patch.object(caller, 'native_read', native), patch.object(caller, 'server_file', server_file):
            if mode == 'good':
                caller.main()
                assert (evidence / 'staging-qualified.json').exists()
            else:
                refuse(caller.main)
        if mode == 'pre-native-refusal':
            assert not (probe / 'request.json').exists() and not (probe / 'once.lock').exists()
        else:
            assert (probe / 'request.json').exists() and (probe / 'once.lock').exists()
            assert (evidence / 'staging-terminal.json').exists()
        if mode == 'uncertain':
            assert calls == ['staging-before']
        passed.append('full main ' + mode)

print(json.dumps({'status': 'PASS', 'controls': passed, 'count': len(passed)}, indent=2))
