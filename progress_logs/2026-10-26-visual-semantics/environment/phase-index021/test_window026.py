"""Full-main source controls: refusal/uncertainty never resends or stops RPCS3."""
import contextlib
import io
import json
from pathlib import Path, PosixPath
import subprocess
import tempfile
from types import SimpleNamespace
from unittest.mock import patch

SOURCE = Path(__file__).with_name('window026.py').read_text()
passed = []
for mode in ('success', 'ineligible', 'changed-lifecycle', 'uncertain', 'observer-refusal'):
    with tempfile.TemporaryDirectory() as directory:
        root = PosixPath(directory)
        evidence = root / 'evidence'
        out = evidence / 'client'
        out.mkdir(parents=True)
        context = dict(instance='owned', phase='hellmouth-descent', scene='hellmouth-descent',
                       sceneEpoch=1, observationEpoch=0)
        (out / 'crota-context026.json').write_text(json.dumps(context))
        (out / 'alive-eligibility.json').write_text(json.dumps(dict(
            owned_before={'owner': 42}, process=[99, 123])))
        (out / 'ammo-ready.json').write_text(json.dumps(dict(owner=42, active_slot=2,
            weapons=[dict(slot=2, definition='80a6a0a0', loaded=2)])))
        current = dict(context, interrupted=False, checkpointRequired=False,
                       stats=dict(deaths=0, kills=0))
        calls, events, labels = [], [], []
        clock = [0.0]
        published = [False]

        class Database:
            def __enter__(self):
                return self

            def __exit__(self, *args):
                pass

            def execute(self, query, parameters):
                return SimpleNamespace(fetchone=lambda: (4 + current['stats']['deaths'] + len(events),
                    json.dumps({'state': current})),
                    fetchall=lambda: [(10, json.dumps(event)) for event in events])

        def run(argv, **kwargs):
            calls.append(argv)
            code = 0
            if 'r1' in argv:
                current['stats']['deaths'] = 1
                if mode == 'changed-lifecycle':
                    current['observationEpoch'] = 1
            elif 'square' in argv:
                events.append({'type': 'player.respawned'})
            elif any(str(arg).endswith('request026.py') for arg in argv):
                labels.append(argv[-1])
                if argv[-1] == 'publish':
                    if mode == 'uncertain':
                        code = 2
                    else:
                        published[0] = True
                        events.append({'type': 'player.respawned'})
            elif '/run/observer/sample023.py' in argv:
                name = PosixPath(argv[-1]).name
                value = dict(status='sampled', lifetime=dict(Phase=3,
                    PhaseIndex=1 if published[0] else 0, PhaseHash='904f3e56'),
                    eligibility_before={'eligible': mode != 'ineligible'},
                    eligibility_after=dict(eligible=mode != 'ineligible',
                        effective_key={'true': True}, avatar_word='ffffffff', pending_kind=3))
                if published[0] and mode == 'observer-refusal':
                    value = dict(status='refused', stage='avatar/pending-state', error='transition')
                    code = 2
                (out / name).write_text(json.dumps(value))
            elif '/run/observer/read_crota_binding023.py' in argv:
                code = 0 if published[0] else 2
            return subprocess.CompletedProcess(argv, code, stdout='', stderr='')

        def wait(**kwargs):
            clock[0] = max(clock[0], 45)
            return 0

        def path(value):
            return evidence if str(value).startswith('/mnt/nas/') else root / 'run'

        with patch('pathlib.Path', side_effect=path), \
                patch('sqlite3.connect', return_value=Database()), \
                patch('subprocess.run', side_effect=run), \
                patch('subprocess.Popen', return_value=SimpleNamespace(pid=7, wait=wait)), \
                patch('time.time', side_effect=lambda: clock[0]), \
                patch('time.monotonic', side_effect=lambda: clock[0]), \
                patch('time.sleep', side_effect=lambda seconds: clock.__setitem__(0, clock[0] + seconds)), \
                contextlib.redirect_stdout(io.StringIO()):
            namespace = {'__name__': 'window026_controls'}
            exec(compile(SOURCE, 'window026.py', 'exec'), namespace)
            namespace['main']()
        result = json.loads((out / 'window-result026.json').read_text())
        assert 'error' not in result, result
        assert result['ordinary_R1'] == 1 and result['client_left_running_for_supervisor']
        assert len(result['samples']) == 7 and clock[0] >= 45
        expected = 0 if mode in ('ineligible', 'changed-lifecycle') else 1
        assert result['publish_invocations'] == labels.count('publish') == expected
        assert not any('stop' in argv or argv[:2] == ['docker', 'inspect'] for argv in calls)
        if published[0]:
            assert not result['manual_Square'] and result['automatic_respawn_receipt']
        if mode == 'uncertain':
            assert result['publish_result']['returncode'] == 2
            assert result['manual_Square']
        passed.append(mode + ': exact publication count, independent45s clip, no automatic stop')
print(json.dumps(dict(status='PASS', count=len(passed), controls=passed,
                      actual_guest_connections_writes_launches=0), indent=2))
