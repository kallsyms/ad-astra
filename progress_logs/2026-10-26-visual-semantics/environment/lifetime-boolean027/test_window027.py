"""Full-main both-branch/order controls; no native, network, inputs or writes."""
import contextlib
import io
import json
from pathlib import Path, PosixPath
import subprocess
import tempfile
from types import SimpleNamespace
from unittest.mock import patch
import request027

SOURCE = Path(__file__).with_name('window027.py').read_text()
passed = []
for leg, mode in (('A', 'held-down'), ('B', 'recreated'), ('A', 'wrong-staged-map'),
                  ('B', 'changed-lifecycle'), ('B', 'uncertain'), ('B', 'observer-refusal'),
                  ('B', 'wrong-dead-map'), ('B', 'parameter-uncertain')):
    with tempfile.TemporaryDirectory() as directory:
        root = PosixPath(directory)
        evidence_parent = root / 'evidence'
        evidence = evidence_parent / ('runtime-Boolean' + leg + '027/evidence')
        out = evidence / 'client'
        out.mkdir(parents=True)
        context = dict(instance='owned', phase='hellmouth-descent', scene='hellmouth-descent',
                       sceneEpoch=1, observationEpoch=0)
        (out / 'crota-context027.json').write_text(json.dumps(context))
        (out / 'alive-eligibility.json').write_text(json.dumps(dict(owned_before={'owner': 42}, process=[99, 123])))
        (out / 'ammo-ready.json').write_text(json.dumps(dict(owner=42, active_slot=2,
            weapons=[dict(slot=2, definition='80a6a0a0', loaded=2)])))
        current = dict(context, interrupted=False, checkpointRequired=False, stats=dict(deaths=0, kills=0))
        calls, events, labels = [], [], []
        clock = [0.0]
        indexed, staged = [False], [False]

        class Database:
            def __enter__(self): return self
            def __exit__(self, *args): pass
            def execute(self, query, parameters):
                return SimpleNamespace(fetchone=lambda: (4 + current['stats']['deaths'] + len(events),
                    json.dumps({'state': current})), fetchall=lambda: [(10, json.dumps(e)) for e in events])

        def run(argv, **kwargs):
            calls.append(argv)
            code = 0
            if 'r1' in argv:
                assert labels == ['inspect', 'capture', 'parameters', 'inspect-index', 'capture-index']
                current['stats']['deaths'] = 1
                if mode == 'changed-lifecycle': current['observationEpoch'] = 1
            elif 'square' in argv:
                assert clock[0] >= 20
                events.append({'type': 'player.respawned'})
            elif any(str(a).endswith('request027.py') for a in argv):
                label = argv[-2]
                assert argv[-1] == leg
                labels.append(label)
                if label == 'parameters':
                    assert current['stats']['deaths'] == 0
                    code = 2 if mode == 'parameter-uncertain' else 0
                    staged[0] = code == 0
                elif label == 'publish':
                    assert current['stats']['deaths'] == 1 and staged[0]
                    code = 2 if mode == 'uncertain' else 0
                    indexed[0] = code == 0
            elif '/run/observer/sample027.py' in argv:
                name = PosixPath(argv[-1]).name
                recreated = indexed[0] and leg == 'B'
                alive = current['stats']['deaths'] == 0
                effective = True if not staged[0] else leg == 'B'
                if mode == 'wrong-staged-map' and staged[0]: effective = not effective
                if mode == 'wrong-dead-map' and not alive: effective = not effective
                sample = dict(eligible=False, block_predicate={'value': False},
                    effective_key={'typed_boolean': True, 'true': effective},
                    completed_unix=clock[0], avatar_word='live' if alive or recreated else 'ffffffff',
                    pending_kind=0xffffffff)
                params = dict(count=1 if staged[0] else 0, entries=[dict(key='6fe14f01', type='80800004', boolean=leg == 'B')] if staged[0] else [])
                value = dict(status='sampled', lifetime=dict(Phase=3, PhaseIndex=1 if indexed[0] else 0,
                    PhaseHash='904f3e56', parameters=params), eligibility_before=sample, eligibility_after=sample)
                if indexed[0] and mode == 'observer-refusal':
                    value = dict(status='refused', stage='avatar/pending-state', error='transition')
                    code = 2
                (out / name).write_text(json.dumps(value))
            elif '/run/observer/read_crota_binding023.py' in argv:
                code = 0 if indexed[0] and leg == 'B' else 2
            if code and kwargs.get('check'):
                raise subprocess.CalledProcessError(code, argv)
            return subprocess.CompletedProcess(argv, code, stdout='', stderr='')

        def wait(**kwargs):
            clock[0] = max(clock[0], 45)
            return 0

        def path(value):
            return evidence_parent if str(value).startswith('/mnt/nas/') else root / 'run'

        with patch.dict('os.environ', {'BOOLEAN027_LEG': leg}), \
                patch('pathlib.Path', side_effect=path), patch('sqlite3.connect', return_value=Database()), \
                patch('subprocess.run', side_effect=run), \
                patch('subprocess.Popen', return_value=SimpleNamespace(pid=7, wait=wait)), \
                patch('time.time', side_effect=lambda: clock[0]), \
                patch('time.monotonic', side_effect=lambda: clock[0]), \
                patch('time.sleep', side_effect=lambda seconds: clock.__setitem__(0, clock[0] + seconds)), \
                contextlib.redirect_stdout(io.StringIO()):
            namespace = {'__name__': 'window027_controls'}
            exec(compile(SOURCE, 'window027.py', 'exec'), namespace)
            namespace['main']()
        result = json.loads((out / 'window-result027.json').read_text())
        assert result['client_left_running_for_supervisor']
        assert result['parameter_invocations'] == labels.count('parameters') == 1
        preparation_refused = mode in ('wrong-staged-map', 'parameter-uncertain')
        assert result['ordinary_R1'] == (0 if preparation_refused else 1)
        expected = 0 if preparation_refused or mode in ('changed-lifecycle', 'wrong-dead-map') else 1
        assert result['publish_invocations'] == labels.count('publish') == expected
        assert not any('stop' in argv for argv in calls)
        if preparation_refused:
            assert 'error' in result and 'recording' not in result
        else:
            assert 'error' not in result and len(result['samples']) == 9 and clock[0] >= 45
            if indexed[0] and leg == 'B': assert not result['manual_Square']
            else: assert result['manual_Square']
        passed.append(leg + '/' + mode + ': separate stage/read/death/index,0or1publication,healthyclient retained')
print(json.dumps(dict(status='PASS', count=len(passed), controls=passed, actual_guest_connections_writes_launches=0), indent=2))
