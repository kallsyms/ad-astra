#!/usr/bin/env python3
"""Exercise complete private F33 batch order, cleanup and fail-closed host IO."""
import copy
import hashlib
import importlib.util
import json
from pathlib import Path
import subprocess
import sys
import tempfile
from unittest.mock import patch

HERE = Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location('f33_batch', HERE / 'filter-operation-run-batch002.py')
batch = importlib.util.module_from_spec(spec)
spec.loader.exec_module(batch)


def exercise(failure=None):
    with tempfile.TemporaryDirectory(prefix='f33-batch-offline-') as temporary:
        root = Path(temporary)
        out = root / 'filter-operation001'
        out.mkdir(); (root / 'probe').mkdir()
        pose = dict(position=[32, -136, 6.8], angles=[2.5, 0], quaternion=[0, 0, 1, 0])
        console = dict(qualified=True, pid=3, start_ticks=5, guardian=7, current=152, player=pose,
                       player_after=pose, component_handle=11, target=dict(entity_handle='03fb802e'),
                       controller=dict(generation=1, enabled=1, sensed=[1, 0]),
                       native_filter=dict(required=1, key='4c63792c', family=33, index=67))
        player = dict(console, native=dict(tokens=[batch.TOKEN], character_key='200000000ef35ec8', unchanged=[1, 2]))
        f33 = dict(console, stage='original', native=dict(player=dict(candidates=[7]), selectors=dict(Player=1),
                                                        filter=dict(cache_words=[1, batch.TOKEN])))
        for name, value in [('console', console), ('player', player), ('filter', f33)]:
            (out / ('qualified-' + name + '.json')).write_text(json.dumps(value))
        (root / 'oracle.png').write_bytes(b'offline original image stub')
        (out / 'positive-oracle.json').write_text(json.dumps(dict(prompt='Deploy Ghost', session='owned',
            image='oracle.png', sha256=hashlib.sha256((root / 'oracle.png').read_bytes()).hexdigest())))
        state = dict(retained={'ObjectTokens':[batch.TOKEN]}, effective={'ObjectTokens':[batch.TOKEN]},
                     console={'held':True}, filter={'Hash':batch.TOKEN}, original=True, operation=0)
        requests, images, reads = [], [], []
        stage = 'original'
        replace_original = Path.replace

        def replace(path, target):
            nonlocal stage, state
            result = replace_original(path, target)
            item = json.loads(Path(target).read_text())
            requests.append(item)
            assert item['domain'] == 'player_filter_operation' and item['family'] == 33
            assert item['sensor_name'] == 'sp_placement_array._object_filter'
            response = dict(session_id='owned', catalog='devils-lair', activity='owned-activity', generation=1,
                            occurrence=2, epoch=0, current=dict(Index=152), character_key='200000000ef35ec8')
            if item['action'] == 'capture':
                response['baseline'] = copy.deepcopy(state); status = 'observed'
            else:
                response['before'] = copy.deepcopy(state)
                stage = ('original' if item['action'] == 'restore' else
                         'exclude' if item.get('value') == 1 else 'include')
                state['original'], state['operation'] = stage == 'original', int(stage == 'exclude')
                state['filter'] = {'Hash':batch.TOKEN, 'Player':None if stage == 'original' else state['operation']}
                response['committed'] = copy.deepcopy(state['filter']); status = 'written'
                if failure == 'uncertain' and stage == 'exclude':
                    status = 'publication_error_state_may_be_uncertain'
            with (root / 'probe/receipts.jsonl').open('a') as stream:
                json.dump(dict(case_id=item['case_id'], binary_sha256=batch.BINARY, status=status, result=response), stream)
                stream.write('\n')
            return result

        def native(command):
            if 'screenshot' in command:
                path = root / command[command.index('screenshot') + 1].removeprefix('/run/evidence/')
                path.write_bytes(b'offline screenshot stub'); images.append(str(path))
            else:
                path = root / command[command.index('--output') + 1].removeprefix('/run/evidence/')
                script = command[1]
                if script.endswith('read_lair_filter_reference.py'):
                    value = copy.deepcopy(console)
                    if failure == 'pose' and stage == 'exclude':
                        value['player_after']['position'][0] += 1
                elif script.endswith('read_lair_player_tokens.py'):
                    value = copy.deepcopy(player)
                    assert json.loads(command[command.index('--tokens') + 1]) == [batch.TOKEN]
                else:
                    assert script.endswith('filter-operation-readonly.py')
                    assert command[command.index('--stage') + 1] == stage
                    value = copy.deepcopy(f33)
                    value['native']['filter']['cache_words'] = [1] if stage == 'original' else [2, int(stage == 'exclude')]
                path.write_text(json.dumps(value)); reads.append(str(path))
            return subprocess.CompletedProcess(command, 0, stdout='', stderr='')

        failed = False
        with patch.object(batch, 'ROOT', root), patch.object(batch, 'OUT', out), patch.object(batch, 'docker', native), \
                patch.object(Path, 'replace', replace), patch.object(batch.time, 'sleep'), \
                patch.object(sys, 'argv', ['batch', '--session', 'owned']):
            try:
                batch.main()
            except RuntimeError:
                failed = True
        assert failed == (failure is not None)
        if failed:
            assert (out / 'case001/failure.json').exists()
            assert not any(r['action'] == 'restore' for r in requests), 'automatic uncertain cleanup'
            assert not (out / 'case001/completed.json').exists()
        else:
            assert len(requests) == 6 and len(images) == 6 and len(reads) == 36
            assert [r['action'] for r in requests] == ['capture', 'setup', 'publish', 'publish', 'publish', 'restore']
            assert [r.get('value') for r in requests[2:5]] == [0, 1, 0]
            assert stage == 'original' and (out / 'case001/completed.json').exists()
        return dict(failure=failure, failed_closed=failed, requests=len(requests), images=len(images), native_observations=len(reads))


if __name__ == '__main__':
    result = dict(scope='Complete batch against host/native stubs only; no game/controller/server actions.',
                  source_sha256=hashlib.sha256((HERE / 'filter-operation-run-batch002.py').read_bytes()).hexdigest(),
                  results=[exercise(), exercise('uncertain'), exercise('pose')])
    path = HERE / 'filter-operation-batch-preflight002.json'
    with path.open('x') as stream:
        json.dump(result, stream, indent=2); stream.write('\n')
    print(json.dumps(result))
