"""Execute the real observer with two ordinary lifecycle/refusal sequences."""
import contextlib
import io
import json
from pathlib import Path, PosixPath
import subprocess
import tempfile
from types import SimpleNamespace
from unittest.mock import patch

SOURCE = Path(__file__).with_name('observe_control025.py').read_text()
passed = []
for refusal in (False, True):
    with tempfile.TemporaryDirectory() as directory:
        root = PosixPath(directory)
        evidence = root / 'evidence'
        out = evidence / 'client'
        out.mkdir(parents=True)
        (evidence / 'probe').mkdir()
        (out / 'crota-context025.json').write_text(json.dumps(dict(instance='owned',
            phase='hellmouth-descent', scene='hellmouth-descent', sceneEpoch=1,
            observationEpoch=0)))
        alive = dict(effective_key={'true': True}, owned_before={'owner': 42})
        (out / 'alive-eligibility.json').write_text(json.dumps(alive))
        (out / 'ammo-ready.json').write_text(json.dumps(dict(owner=42, active_slot=2,
            weapons=[dict(slot=2, definition='80a6a0a0', loaded=2)])))
        (out / 'alive-lifetime023.json').write_text(json.dumps(dict(lifetime=dict(
            Phase=3, PhaseIndex=0, PhaseHash='904f3e56'))))
        state = dict(phase='hellmouth-descent', scene='hellmouth-descent', sceneEpoch=1,
                     observationEpoch=0, completed=False, interrupted=False,
                     checkpointRequired=False, stats=dict(kills=0, deaths=0))
        calls, events = [], []
        clock = [0.0]

        def path(value):
            return evidence if str(value).startswith('/mnt/nas/') else root / 'run'

        class Database:
            def __enter__(self):
                return self

            def __exit__(self, *args):
                pass

            def execute(self, query, parameters):
                return SimpleNamespace(
                    fetchone=lambda: (4 + state['stats']['deaths'] + len(events),
                                      json.dumps({'state': state})),
                    fetchall=lambda: [(10, json.dumps(event)) for event in events])

        def run(argv, **kwargs):
            calls.append(argv)
            if 'r1' in argv:
                state['stats']['deaths'], state['observationEpoch'] = 1, 1
            elif 'square' in argv:
                events.append({'type': 'player.respawned'})
            elif '/run/observer/read_eligibility023.py' in argv:
                (out / 'immediate-before-death.json').write_text(json.dumps(dict(
                    effective_key={'true': True}, avatar_word='18fac01e')))
            elif '/run/observer/sample023.py' in argv:
                value = (dict(status='refused', stage='logical-player', error='retired')
                         if refusal else dict(status='sampled', lifetime={'PhaseIndex': 0},
                                              eligibility_after={'eligible': True}))
                (out / PosixPath(argv[-1]).name).write_text(json.dumps(value))
            code = 2 if refusal and '/run/observer/sample023.py' in argv else 0
            return subprocess.CompletedProcess(argv, code, stdout='', stderr='')

        def wait(**kwargs):
            clock[0] = max(clock[0], 45.0)
            return 0

        with patch('pathlib.Path', side_effect=path), \
                patch('sqlite3.connect', return_value=Database()), \
                patch('subprocess.run', side_effect=run), \
                patch('subprocess.Popen', return_value=SimpleNamespace(pid=7, wait=wait)), \
                patch('time.time', side_effect=lambda: clock[0]), \
                patch('time.monotonic', side_effect=lambda: clock[0]), \
                patch('time.sleep', side_effect=lambda seconds: clock.__setitem__(0, clock[0] + seconds)), \
                contextlib.redirect_stdout(io.StringIO()):
            exec(compile(SOURCE, 'observe_control025.py', 'exec'), {})
        result = json.loads((out / 'control-result.json').read_text())
        assert 'error' not in result, result
        assert result['normal_fire_count'] == 1 and len(result['samples']) == 4
        assert len(result['manual_recovery_inputs']) == 1
        assert result['client_left_running_for_supervisor']
        assert all(row['state']['observationEpoch'] == 1 for row in result['observed_lifecycle'])
        assert not any('stop' in argv or 'inspect' in argv for argv in calls)
        assert clock[0] >= 45 and not (evidence / 'closure.json').exists()
        if refusal:
            assert all(sample['native_status'] == 'refused' for sample in result['samples'])
        passed.append('native refusal continues' if refusal else 'ordinary observationEpoch change continues')
print(json.dumps(dict(status='PASS', controls=passed, count=2,
                      actual_guest_connections_writes_launch_stop=0), indent=2))
