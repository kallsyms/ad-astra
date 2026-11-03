"""Reproduce the exact cached JSON predicate without connecting to PINE."""

from pathlib import Path
import hashlib
import importlib.util
import json
import sys
from unittest.mock import patch

HERE = Path(__file__).parent
SOURCE = Path('/tmp/d1-visual-semantics-20261026/source/tools')
sys.path.insert(0, str(SOURCE))
import rpcs3_memory
import rpcs3_assist_probe


class Client:
    def __init__(self, lifetime):
        self.lifetime = lifetime

    def query_string(self, key):
        return {'uuid': self.lifetime['uuid'], 'id': 'NPUB31202', 'game-version': '01.24'}[key]

    def status(self):
        return {'status': 'running'}

    def read(self, operation, address):
        if address == 0x01B28210:
            return 0x60000000
        if address == 0x60001000 - 0x90 + 0xC:
            return self.lifetime['owner']
        raise AssertionError(('unexpected native read in offline stub', operation, address))


def main():
    spec = importlib.util.spec_from_file_location('mode3_reader', HERE / 'P01-read-waypoint-mode3-005.py')
    reader = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(reader)
    original = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/trial-001/client/P01-MAP-MODE3-005-original-map1-native.json')
    captured = json.loads(original.read_text())
    lifetime = captured['lifetime']
    client = Client(lifetime)
    process = tuple(lifetime['process'])
    camera = dict(player_index=0, camera_mode=4)
    outcomes = []
    with patch.object(rpcs3_assist_probe, 'process_identity', return_value=process), \
         patch.object(rpcs3_memory, 'pose_snapshot', return_value=camera), \
         patch.object(rpcs3_memory, 'referenced_player_transform', return_value=0x60001000):
        try:
            rpcs3_memory.relocation_lifetime(client, expected=lifetime)
        except RuntimeError as error:
            assert str(error) == 'game process identity changed during relocation'
            outcomes.append(dict(case='original-JSON-list', result='refused', exact_error=str(error)))
        else:
            raise AssertionError('original cached predicate unexpectedly passed')
        normalized = reader.cached_lifetime(lifetime)
        actual, _ = rpcs3_memory.relocation_lifetime(client, expected=normalized)
        assert actual == normalized
        outcomes.append(dict(case='same-integers-normalized-tuple', result='passed'))
        for field, changed in [('process', (process[0] + 1, process[1])),
                               ('process', (process[0], process[1] + 1)),
                               ('owner', lifetime['owner'] + 1), ('uuid', 'wrong-executable')]:
            wrong = dict(normalized)
            wrong[field] = changed
            try:
                rpcs3_memory.relocation_lifetime(client, expected=wrong)
            except RuntimeError as error:
                outcomes.append(dict(case='changed-' + field + '-' + str(changed), result='refused', exact_error=str(error)))
            else:
                raise AssertionError('identity guard weakened: ' + field)
    for pair in ([0, 1], [1], [True, 2], 'bad'):
        malformed = dict(lifetime, process=pair)
        try:
            reader.cached_lifetime(malformed)
        except ValueError:
            outcomes.append(dict(case='malformed-process-' + str(pair), result='refused'))
        else:
            raise AssertionError('malformed cached identity accepted')
    report = dict(status='passed', exact_original=str(original), original_sha256=hashlib.sha256(original.read_bytes()).hexdigest(),
                  original_process=lifetime['process'], actual_process_representation='tuple',
                  diagnosis='JSON list versus process_identity tuple compares unequal before any cached sensor read; same PID/starttime integers are restored to tuple. No ownership predicate/value changes.',
                  actual_shared_helper_sha256=hashlib.sha256(Path(rpcs3_memory.__file__).read_bytes()).hexdigest(),
                  outcomes=outcomes, no_PINE_or_native_write=True)
    print(json.dumps(report))


if __name__ == '__main__':
    main()
