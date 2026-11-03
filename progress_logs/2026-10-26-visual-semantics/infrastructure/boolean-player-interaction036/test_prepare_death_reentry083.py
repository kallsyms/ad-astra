"""Check prearmed preparation ordering without game, DB or memory writes."""
import contextlib
import io
import json
from pathlib import Path, PosixPath
import sys
import tempfile
from types import SimpleNamespace
from unittest.mock import patch

HERE = Path(__file__).resolve().parent
sys.path[:0] = [str(HERE), str(HERE.parents[1] / 'environment/phase-index021'),
               str(HERE.parent / 'waypoint-kind053'), str(HERE.parents[3] / 'tools')]
import control083
from test_request083 import fixtures

source = (HERE / 'prepare_death_reentry083.py').read_text()
passed = []
for mode in ('already-loaded', 'fill-and-reload', 'foreign-hardware', 'wrong-map', 'stale-digital'):
    with tempfile.TemporaryDirectory() as directory:
        root = PosixPath(directory)
        out = root / 'evidence/runtime-B/evidence/client/reentry1/client'
        out.mkdir(parents=True)
        proof = out.parents[2] / 'probe/requests-reentry1'
        proof.mkdir(parents=True)
        scope = fixtures('B')[0]
        scope['result']['activity'] = 'owned'
        (proof/'inspect.receipt.json').write_text(json.dumps(scope))
        (out / 'identity-before-world083.json').write_text(json.dumps(dict(identity=dict(hardware={'2000000011f35ec8': 'ours'}))))
        calls, fills, clocks = [], [], []
        loaded = [2 if mode == 'already-loaded' else 0]
        body = dict(owner=42, hardware_sha256='foreign' if mode == 'foreign-hardware' else 'ours')
        state = dict(phase='hellmouth-descent', scene='hellmouth-descent', sceneEpoch=1,
                     observationEpoch=0, stats=dict(deaths=0, kills=0))

        class Database:
            def __enter__(self): return self
            def __exit__(self, *args): pass
            def execute(self, query):
                return [('owned', json.dumps(dict(activity='crotas-end',
                    owner='generated-destination/generated-destination:titan-light8', state=state)))]

        def execute(phase, argv):
            assert phase == 'B'
            if '-c' in argv:
                if 'inspect(PineClient' not in argv[-1]: return '[9,10]'
                after = bool(clocks)
                value = dict(process=[9,10], uuid='same', selected_user=0, user_root=1,
                    controller=2, config_root=3, stage=36, effective_substate=0,
                    stage_minimum_ms=0, inactivity_threshold_ms=900000,
                    clock_ready=0, clock_source='fallback_thread_local_unobserved', clock_ms=None,
                    digital_ms=100 + int(after and mode != 'stale-digital'),
                    analog_ms=100 + int(after), combined_ms=100 + int(after))
                clocks.append(value)
                return json.dumps(value)
            if '/run/observer/read_crota_binding023.py' in argv:
                (out / 'owned-body083.jsonl').write_text(json.dumps(body) + '\n')
            elif '/run/observer/read_eligibility023.py' in argv:
                (out / 'alive-eligibility.json').write_text('{}')
            elif '/run/observer/sample083.py' in argv:
                native = fixtures('B')[2]
                for name in ('eligibility_before', 'eligibility_after'): native[name]['avatar_word'] = '00010001'
                if mode == 'wrong-map': native['eligibility_after']['effective_key']['true'] = False
                (out / 'alive-source083.json').write_text(json.dumps(native))
            elif '/run/tools/rpcs3_ammo_assist.py' in argv:
                if '--fill' in argv: fills.append(argv)
                return json.dumps(dict(owner=42, active_slot=2, weapons=[dict(slot=2,
                    definition='80a6a0a0', loaded=loaded[0], reserve=0)]))
            return ''

        def ctl(phase, *arguments):
            calls.append(arguments)
            if 'square' in arguments: loaded[0] = 2

        def path(value):
            return root / 'evidence' if str(value).startswith('/mnt/nas/') else root / 'run'

        failure = None
        with patch('pathlib.Path', side_effect=path), patch('sqlite3.connect', return_value=Database()), \
                patch.object(control083, 'execute', side_effect=execute), patch.object(control083, 'ctl', side_effect=ctl), \
                patch('time.time', return_value=100.5), patch('time.sleep'), contextlib.redirect_stdout(io.StringIO()):
            namespace = dict(__name__='preparation083_control')
            exec(compile(source, 'prepare_death_reentry083.py', 'exec'), namespace)
            try: namespace['main']('B')
            except (RuntimeError, AssertionError) as error: failure = error
        result = json.loads((out / 'preparation083.json').read_text())
        assert not any('r1' in row for row in calls)
        if mode in ('already-loaded', 'fill-and-reload'):
            assert failure is None and result['status'] == 'ready'
            assert len(fills) == (mode == 'fill-and-reload')
        else:
            assert failure is not None and result['status'] == 'refused'
            if mode in ('foreign-hardware', 'wrong-map'): assert not calls and not fills
        passed.append(mode)
print(json.dumps(dict(status='PASS', controls=passed, actual_native_inputs_or_writes=0)))
