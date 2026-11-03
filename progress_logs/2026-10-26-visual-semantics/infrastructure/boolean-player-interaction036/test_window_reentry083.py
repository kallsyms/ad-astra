"""Execute the complete prepared sequence with injected native/transport states."""
import contextlib
import copy
import io
import json
from pathlib import Path, PosixPath
import sys
import subprocess
import tempfile
from types import SimpleNamespace
from unittest.mock import patch

HERE = Path(__file__).resolve().parent
sys.path[:0] = [str(HERE), str(HERE.parents[1] / 'environment/phase-index021'),
               str(HERE.parent / 'waypoint-kind053')]
import control083
from test_request083 import fixtures

source = (HERE / 'window_reentry083.py').read_text()
passed = []
for phase, mode in (('B', 'recreated'), ('B', 'missed-shot'),
                    ('B', 'wrong-alive-map'), ('B', 'wrong-dead-map'),
                    ('B', 'changed-epoch'), ('B', 'uncertain')):
    with tempfile.TemporaryDirectory() as directory:
        root = PosixPath(directory)
        evidence = root / 'evidence' / ('runtime-' + phase) / 'evidence'
        out = evidence / 'client/reentry1/client'
        out.mkdir(parents=True)
        proof=evidence/'probe/requests-reentry1'
        proof.mkdir(parents=True)
        for label,row in zip(('inspect','capture'),fixtures(phase)[:2]):
            (proof/(label+'.receipt.json')).write_text(json.dumps(row))
        context = dict(instance='owned', phase='hellmouth-descent', scene='hellmouth-descent',
                       sceneEpoch=1, observationEpoch=0)
        (out / 'crota-context083.json').write_text(json.dumps(context))
        (out / 'alive-eligibility.json').write_text(json.dumps(dict(owned_before=dict(owner=42), process=[9, 10])))
        (out / 'ammo-ready.json').write_text(json.dumps(dict(owner=42, active_slot=2,
            weapons=[dict(slot=2, definition='80a6a0a0', loaded=2)])))
        current = dict(context, interrupted=False, checkpointRequired=False, stats=dict(deaths=0, kills=0))
        clock, published = [100.0], [False]
        labels, events, inputs = ['inspect','capture'], [], []

        class Database:
            def __enter__(self): return self
            def __exit__(self, *args): pass
            def execute(self, *args):
                return SimpleNamespace(fetchone=lambda: (10 + len(events), json.dumps(dict(state=current))),
                                       fetchall=lambda: [(20, json.dumps(e)) for e in events])

        def ctl(actual_phase, *arguments):
            assert actual_phase == phase
            inputs.append(arguments)
            if any('reentry-r1-083.yml' in str(a) for a in arguments):
                assert labels == ['inspect', 'capture']
                current['stats']['deaths'] = 0 if mode == 'missed-shot' else 1
                if mode == 'changed-epoch': current['observationEpoch'] += 1
            if 'square' in arguments:
                events.append(dict(type='player.respawned'))

        def run(argv, **kwargs):
            code = 0
            if any(str(a).endswith('request_reentry083.py') for a in argv):
                label = argv[-2]
                assert argv[-1] == phase
                labels.append(label)
                if label == 'publish':
                    assert current['stats']['deaths'] == 1
                    code = 2 if mode == 'uncertain' else 0
                    published[0] = code == 0
            elif '/run/observer/sample083.py' in argv:
                name = PosixPath(argv[-1]).name
                native = fixtures(phase)[2]
                alive = current['stats']['deaths'] == 0 or (published[0] and phase == 'B')
                for key in ('eligibility_before', 'eligibility_after'):
                    native[key].update(avatar_word='00010001' if alive else 'ffffffff',
                                       completed_unix=clock[0], eligible=phase == 'B' and not alive)
                    if (mode == 'wrong-alive-map' and current['stats']['deaths'] == 0 or
                            mode == 'wrong-dead-map' and current['stats']['deaths'] == 1):
                        native[key]['effective_key']['true'] = not (phase == 'B')
                if published[0]: native['lifetime']['PhaseIndex'] = 1
                (out / name).write_text(json.dumps(native))
            elif '/run/observer/read_crota_binding023.py' in argv:
                code = 0 if published[0] and phase == 'B' else 2
            if code and kwargs.get('check'):
                raise subprocess.CalledProcessError(code, argv)
            return subprocess.CompletedProcess(argv, code, stdout='', stderr='')

        def path(value):
            return root / 'evidence' if str(value).startswith('/mnt/nas/') else root / 'run'

        def wait(**kwargs):
            clock[0] = max(clock[0], 145)
            return 0

        with patch.dict('os.environ', {'COLD083_PHASE': phase}), \
                patch('pathlib.Path', side_effect=path), patch('sqlite3.connect', return_value=Database()), \
                patch.object(control083, 'ctl', side_effect=ctl), patch('subprocess.run', side_effect=run), \
                patch('subprocess.Popen', return_value=SimpleNamespace(pid=7, wait=wait)), \
                patch('time.time', side_effect=lambda: clock[0]), \
                patch('time.monotonic', side_effect=lambda: clock[0]), \
                patch('time.sleep', side_effect=lambda n: clock.__setitem__(0, clock[0] + n)), \
                contextlib.redirect_stdout(io.StringIO()):
            namespace = dict(__name__='window083_control')
            exec(compile(source, 'window_reentry083.py', 'exec'), namespace)
            namespace['main']()
        result = json.loads((out / 'window-result083.json').read_text())
        expected = 0 if mode in ('wrong-alive-map', 'wrong-dead-map', 'changed-epoch', 'missed-shot') else 1
        assert result['publish_invocations'] == labels.count('publish') == expected, result
        assert result['ordinary_R1'] == (0 if mode == 'wrong-alive-map' else 1), result
        assert 'parameters' not in labels and not any('stop' in row for row in inputs)
        assert result['client_left_running_for_supervisor']
        if mode == 'recreated': assert not result['manual_Square']
        if mode == 'uncertain': assert labels.count('publish') == 1 and result['manual_Square']
        passed.append(phase + '/' + mode)
print(json.dumps(dict(status='PASS', controls=passed, actual_native_inputs_or_writes=0)))
