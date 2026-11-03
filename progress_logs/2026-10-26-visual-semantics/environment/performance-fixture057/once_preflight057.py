"""Offline checks of the actual finite caller; never Docker, PINE or a live queue."""

import copy
import hashlib
import importlib.util
import json
from pathlib import Path
import tempfile
from unittest import mock

HERE = Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location('once057', HERE / 'once057.py')
caller = importlib.util.module_from_spec(spec)
spec.loader.exec_module(caller)
checks = []


def refused(name, function):
    try:
        function()
    except (RuntimeError, KeyError, FileNotFoundError):
        checks.append(dict(name=name, result='refused', publish_requests=0))
        return
    raise AssertionError(name + ' did not refuse')


def baseline():
    command = dict(Task=caller.EMPTY, State=caller.EMPTY, Generation=7)
    actor = dict(Enabled=True, Generation=2, Route=None, Commands=None, Passengers=None,
                 Unknown04=1, Unknown05=1)
    performance = dict(Command=command, Arguments=[])
    inspect = dict(status='observed', source_digest=caller.SOURCE, binary_sha256=caller.BINARY,
                   request=dict(action='inspect'), result=dict(session_id='offline-session',
                   catalog='queens-ransom', activity='offline-activity', selection=0x60391bdf,
                   generation=3, occurrence=1, epoch=1, character_key='2000000021f35ec8',
                   current=dict(Index=192, Ordinal=192, Hash=0, Kind=0, Mode=0),
                   states={caller.ACTOR: actor, caller.F40: performance}))
    native = dict(status='observed', result=dict(pid=41, start_ticks=123, guardian=0x1234,
                  current=192, owner='00005678', actor_handle='00002101', actor_address=0x62000000,
                  native_actor_generation=2, F40=dict(resource_handle='00001334', activity=24),
                  raw_command_words=[f'{caller.EMPTY:08x}', f'{caller.EMPTY:08x}', '00000007', '00000000'] + ['00000000'] * 8,
                  child_component=0x63000000, child_handle='00006789',
                  child_status=dict(task_ordinal=18, task_hash='d5b8056c',
                  definition_row_header=[0x816e2479,0x6a0,0x80802315], active_entries=[0],
                  selected_active=False, status_hashes=[], would_match_concrete_child=False), player=dict(address=0x64000000)))
    physics = dict(uuid='PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a',
                   address=0x64000000, position=caller.SUPPORT,
                   camera=dict(camera_mode=4),
                   physics=dict(owner=0x1234, component=0x65000000, body=0x31000000))
    return inspect, native, physics


def main():
    original = baseline()
    caller.idle(*original)
    checks.append(dict(name='paired complete idle baseline', result='pass', publish_requests=0))
    recipient = dict(status='visually-identified-owned-skolas', visible_name='Skolas, Kell of Kells',
                     target_definition='80fe78dc', current=192, pid=41, start_ticks=123,
                     guardian=0x1234, target_owner='00005678', actor_handle='00002101',
                     native_actor_generation=2,
                     placement='ordinary cold spawn; right-stick look only',
                     image=dict(path='/offline/original.png', digest='1' * 64))
    caller.visible_recipient(recipient, original[1])
    checks.append(dict(name='visible recipient matches full actual native lifetime', result='pass', publish_requests=0))
    traversal = copy.deepcopy(recipient)
    traversal['placement'] = 'ordinary bounded traversal and right-stick look; no pose write'
    caller.visible_recipient(traversal, original[1])
    checks.append(dict(name='ordinary traversal retains exact visible native recipient', result='pass', publish_requests=0))
    for key, value in [('visible_name', 'ordinary Captain'), ('target_definition', '80fe78dd'),
                       ('current', 80), ('pid', 42), ('start_ticks', 124),
                       ('guardian', 0x5678), ('target_owner', '00005679'),
                       ('actor_handle', '00002102'), ('native_actor_generation', 3),
                       ('placement', 'unqualified position write')]:
        changed = copy.deepcopy(recipient); changed[key] = value
        refused('visible recipient mismatch ' + key, lambda: caller.visible_recipient(changed, original[1]))
    for before_active, after_active in [([], [0]), ([0], [])]:
        before, after = copy.deepcopy(original[1]), copy.deepcopy(original[1])
        before['result']['child_status']['active_entries'] = before_active
        after['result']['child_status']['active_entries'] = after_active
        caller.same_native(before, after)
        checks.append(dict(name=f'background transition {before_active} to {after_active}',
                           result='pass', publish_requests=0))
    for key, value in [('selected_active', True), ('status_hashes', ['9a5f60c9']),
                       ('task_hash', 'b7db0863'), ('task_ordinal', 0),
                       ('definition_row_header', [0x816e2479, 0x4f0, 0x80802315]),
                       ('would_match_concrete_child', True)]:
        changed = copy.deepcopy(original[1])
        changed['result']['child_status'][key] = value
        refused('fresh target drift ' + key, lambda: caller.same_native(original[1], changed))
    for name, index, mutate in [
        ('server actor generation', 0, lambda d: d['result']['states'][caller.ACTOR].update(Generation=3)),
        ('native F40 generation', 1, lambda d: d['result']['raw_command_words'].__setitem__(2, '00000008')),
        ('native target active', 1, lambda d: d['result']['child_status'].update(active_entries=[0,18], selected_active=True)),
        ('native target status residue', 1, lambda d: d['result']['child_status'].update(status_hashes=['9a5f60c9'])),
        ('native wrong target membership', 1, lambda d: d['result']['child_status'].update(task_hash='b7db0863')),
        ('server owner', 0, lambda d: d['result'].update(character_key='2000000000000001')),
        ('Current', 1, lambda d: d['result'].update(current=96)),
        ('physics owner', 2, lambda d: d['physics'].update(owner=0x9999)),
        ('nonplayable camera', 2, lambda d: d['camera'].update(camera_mode=6)),
        ('invalid physical position', 2, lambda d: d.update(position=[float('nan'), 0, 0])),
    ]:
        changed = copy.deepcopy(original)
        mutate(changed[index])
        refused(name, lambda: caller.idle(*changed))
    for key, value in [('actor_handle', '00002102'), ('child_handle', '00006790'),
                       ('F40', dict(resource_handle='00001335', activity=24)), ('guardian', 0x9999)]:
        changed = copy.deepcopy(original[1]); changed['result'][key] = value
        refused('fresh native drift ' + key, lambda: caller.same_native(original[1], changed))
    for key in ('body', 'component', 'owner'):
        changed = copy.deepcopy(original[2]); changed['physics'][key] += 16
        refused('fresh physical identity ' + key, lambda: caller.same_physics(original[2], changed))
    changed = copy.deepcopy(original[2]); changed['camera']['camera_mode'] = 6
    refused('fresh nonplayable camera', lambda: caller.same_physics(original[2], changed))
    changed = copy.deepcopy(original[2]); changed['position'] = [float('nan'), 0, 0]
    refused('fresh invalid coordinates', lambda: caller.same_physics(original[2], changed))
    for name, position in [('small', [caller.SUPPORT[0] + .01, *caller.SUPPORT[1:]]),
                           ('large', [833.481384, -26.259146, 384.977753])]:
        changed = copy.deepcopy(original[2]); changed['position'] = position
        caller.idle(original[0], original[1], changed)
        motion = caller.same_physics(original[2], changed)
        assert motion['displacement_meters'] > 0 and motion['role'].startswith('observational')
        checks.append(dict(name=name + ' incidental motion logged; exact owned body retained', result='pass', publish_requests=0))

    with tempfile.TemporaryDirectory(prefix='performance057-offline-') as temporary:
        root = Path(temporary); (root / 'probe').mkdir()
        completed = []
        evidence = object.__new__(caller.Once)
        evidence.output = root
        observer = mock.Mock()
        recorder = mock.Mock()
        observer.wait.side_effect = lambda **kwargs: completed.append('observer refused') or 1
        recorder.wait.side_effect = lambda **kwargs: completed.append('recorder completed') or 0
        refused('observer refusal keeps full independent recorder wait',
                lambda: evidence.complete_evidence(observer, recorder))
        assert completed == ['observer refused', 'recorder completed']
        assert json.loads((root / 'evidence-processes.json').read_text()) == dict(
            observation_returncode=1, observation_timed_out=False, recording_returncode=0,
            observer_refusal_does_not_end_recording=True)
        evidence.output = root / 'observer-timeout'; evidence.output.mkdir()
        observer.wait.side_effect = caller.subprocess.TimeoutExpired('offline observer', 23)
        refused('observer timeout still waits for independent recording',
                lambda: evidence.complete_evidence(observer, recorder))
        assert recorder.wait.call_count == 2
        assert json.loads((evidence.output / 'evidence-processes.json').read_text())['observation_timed_out']
        refused('missing original', lambda: caller.pinned(root / 'absent', '0' * 64))
        path = root / 'original.json'; path.write_text('{}')
        refused('wrong original hash', lambda: caller.pinned(path, '0' * 64))
        cases = [('publish', status) for status in ('written', 'rejected', 'publication_error_state_may_be_uncertain',
                                                    'wrong-pair', 'wrong-echo', 'planned')]
        cases += [('inspect', 'observed'), ('capture', 'observed')]
        for action, status in cases:
            output = root / (action + '-' + status); output.mkdir()
            journal = root / 'probe/receipts057.jsonl'
            journal.write_text('')
            block = object.__new__(caller.Once)
            block.q = dict(session_id='offline-session', idle_generation=7)
            block.output, block.publish_attempted = output, False
            publishes = []

            def receipt(_):
                request_path = root / 'probe/request057.json'
                request = json.loads(request_path.read_text())
                publishes.append(request)
                digest = hashlib.sha256(request_path.read_bytes()).hexdigest()
                # Independent shape from visualSemanticsProbeRequest's JSON
                # tags: all four omitted Go zero fields are still emitted.
                echoed = {'field': '', 'value': None, 'setup_state': None, 'parameters': None}
                echoed.update(request)
                record = dict(status='written' if status in ('wrong-pair', 'wrong-echo') else status, request=echoed,
                              case_id=request['case_id'], request_sha256=digest,
                              source_digest=caller.SOURCE, binary_sha256=caller.BINARY,
                              result=dict(committed=dict(Command=request.get('value'), Arguments=[]), committed_record_bits=100))
                if status == 'wrong-pair':
                    record['request_sha256'] = '0' * 64
                if status == 'wrong-echo':
                    record['request']['parameters'] = {}
                with journal.open('a') as stream:
                    stream.write(json.dumps(record) + '\n')

            with mock.patch.object(caller, 'ROOT', root), mock.patch.object(caller.time, 'sleep', side_effect=receipt), \
                 mock.patch.object(caller.subprocess, 'run', side_effect=AssertionError('no external commands')), \
                 mock.patch.object(caller.time, 'monotonic', side_effect=[0, 1, 9] if status == 'planned' else [0, 1, 2, 9]):
                if status in ('written', 'observed'):
                    result = block.request(action)
                    assert result['status'] == status
                else:
                    try:
                        block.request(action)
                    except RuntimeError:
                        pass
                    else:
                        raise AssertionError('uncertain/wrong pairing accepted')
                try:
                    block.request(action)
                except RuntimeError:
                    pass
                else:
                    raise AssertionError('second command accepted')
            assert len(publishes) == 1 and block.publish_attempted == (action == 'publish')
            request = publishes[0]
            assert request['case_id'] == 'ENV-PERFORMANCE057-' + {'publish': 'command', 'inspect': 'fresh-inspect', 'capture': 'capture'}[action]
            assert 'setup_state' not in request and 'parameters' not in request
            if action == 'publish':
                assert request['value'] == dict(Task=0xd5b8056c, State=0x9a5f60c9, Generation=8)
                assert request['field'] == '/Command'
            assert request['deadline_unix_milli'] > 0
            checks.append(dict(name=action + '/' + status + ' exact once handoff/no resend', result='pass', publish_requests=int(action == 'publish'),
                               offline_temporary_queue_only=True))
        block = object.__new__(caller.Once)
        block.q = dict(pid=41, start_ticks=123, vitality_assist013=True,
                       client=dict(id='own-client'), server=dict(id='own-server'))
        block.output, block.processes = root, []
        stops = []
        block.run = lambda *args, **kwargs: stops.append(args)
        block.own = lambda role: 'own-' + role
        def closed(command, **kwargs):
            role = command[-1].split('-')[-1]
            return json.dumps([dict(Id='own-' + role, State=dict(Running=False, Pid=0))])
        with mock.patch.object(caller.subprocess, 'run', side_effect=lambda command, **kwargs: stops.append(command)), \
             mock.patch.object(caller.subprocess, 'check_output', side_effect=closed):
            block.close()
        assert json.loads((root / 'closure.json').read_text())['status'] == 'closed'
        assert stops[0] == ('client', 'python3', '/run/evidence/tools/cleanup_assist013.py')
        assert stops[-2][-1] == 'own-server' and stops[-1][-1] == 'own-client'
        checks.append(dict(name='assist restore before ordinary stop then exact owned server/client PID0', result='pass', publish_requests=0))
    print(json.dumps(dict(status='pass', no_runtime=True, checks=checks,
          caller_sha256=hashlib.sha256((HERE / 'once057.py').read_bytes()).hexdigest(),
          preflight_sha256=hashlib.sha256(Path(__file__).read_bytes()).hexdigest()), indent=2))


if __name__ == '__main__':
    main()
